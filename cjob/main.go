package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	listResTimeWaiting = 3
)

func main() {
	ctx := context.Background()

	client := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
	})
	if err := client.Ping(ctx).Err(); err != nil {
		panic("Unable to connect to Redis: " + err.Error())
	}

	if len(os.Args) < 3 {
		panic("not enough arguments")
	}

	ns := os.Args[1]
	keyJobList := ns + ":job"
	keyResList := ns + ":res"
	files := os.Args[2:]
	filesResultKeys := make([]string, 0, len(files))
	for _, file := range files {
		filesResultKeys = append(filesResultKeys, fmt.Sprintf("%s:res:%s", ns, file))
	}

	// заполнил $ns:job
	if _, err := client.LPush(ctx, keyJobList, files).Result(); err != nil {
		panic("Unable to add job to Redis: " + err.Error())
	}

	for {
		if len(filesResultKeys) == 0 {
			os.Exit(0)
		}

		newFilesResultKeys := make([]string, 0)

		// получил все ключи $ns:res:$file $ns:res:$file ...
		filesResultValues, err := client.MGet(ctx, filesResultKeys...).Result()
		if err != nil {
			panic("Unable to fetch job results from Redis: " + err.Error())
		}

		hasResValue := false
		for i, value := range filesResultValues {
			if value == nil {
				// если ключ не найден, то будем искать его дальше
				newFilesResultKeys = append(newFilesResultKeys, filesResultKeys[i])

				continue
			}

			hasResValue = true
			fileName := fileNameFromResKey(filesResultKeys[i])
			fmt.Printf("%s %s\n", fileName, value)
		}

		if !hasResValue {
			// поймали добавление в ns:res
			if _, err = client.BLPop(ctx, listResTimeWaiting*time.Second, keyResList).Result(); err != nil {
				if !errors.Is(err, redis.Nil) {
					panic("Unable to fetch keyResList from Redis: " + err.Error())
				}
			}
		}
		filesResultKeys = newFilesResultKeys
	}
}

func fileNameFromResKey(key string) string {
	arr := strings.Split(key, ":")
	if len(arr) != 3 {
		return ""
	}

	return arr[2]
}
