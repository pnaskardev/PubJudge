package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"github.com/pnaskardev/pubjudge/worker/config"
	"github.com/redis/go-redis/v9"
)

const (
	stream = "submission"
	group  = "submission_group"
)

var (
	consumer = uuid.New().String()
)

func main() {
	// Containers get their env from compose; a .env file is only for host runs.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		panic(fmt.Sprintf("loading .env: %v", err))
	}
	deps, err := config.Init()
	if err != nil {
		panic("Some Error Occured")
	}

	// The gateway also creates the group, but the worker may start first on an empty Redis.
	groupErr := deps.Cache.Client.XGroupCreateMkStream(context.Background(), stream, group, "$").Err()
	if groupErr != nil && !strings.Contains(groupErr.Error(), "BUSYGROUP") {
		panic(fmt.Sprintf("creating consumer group %s on stream %s: %v", group, stream, groupErr))
	}

	for {
		messages, err := deps.Cache.Client.XReadGroup(context.Background(), &redis.XReadGroupArgs{
			Group:    group,
			Consumer: consumer,
			Streams:  []string{stream, ">"},
			Count:    50,
			// it will keep on listening to messages
			Block: 0,
			NoAck: false,
		}).Result()

		if err != nil {
			panic(err)
		}

		for _, stream := range messages {
			for _, msg := range stream.Messages {
				// Process the message
				fmt.Printf("Processing ID %s with values: %v\n", msg.ID, msg.Values)

				// Acknowledge after succesfull processing
				err := deps.Cache.Client.XAck(context.Background(), stream.Stream, group, msg.ID).Err()
				if err != nil {
					fmt.Printf("Failed to ack message %s: %v\n", msg.ID, err)
				}
			}
		}
	}

	// c := make(chan os.Signal, 1)                    // Create channel to signify a signal being sent
	// signal.Notify(c, os.Interrupt, syscall.SIGTERM) // When an interrupt or termination signal is sent, notify the channel

	// // This blocks the main thread until an interrupt is received
	// _ = <-c
	// fmt.Println("Gracefully shutting down...")
	// // _ = app.Shutdown()

	// fmt.Println("Running cleanup tasks...")

	// Your cleanup tasks go here
	// config.CloseDBConnection()
	// config.CloseCacheConnection()
}
