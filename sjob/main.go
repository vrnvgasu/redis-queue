package main

import (
	"context"
	"crypto/sha1"
	"fmt"
	"io"
	"os"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	client := redis.NewClient(&redis.Options{
		Addr: "127.0.0.1:6379",
	})
	if err := client.Ping(ctx).Err(); err != nil {
		panic("Unable to connect to Redis: " + err.Error())
	}

	if len(os.Args) < 2 {
		panic("not enough arguments")
	}

	ns := os.Args[1]
	keyJobList := ns + ":job"
	keyResList := ns + ":res"

	for {
		fileName, err := client.BRPopLPush(ctx, keyJobList, keyJobList, 0).Result()
		if err != nil {
			panic("Unable to retrieve job list: " + err.Error())
		}

		fileSHA1, err := calculateFileSHA1(fileName)
		if err != nil {
			panic("Unable to calculate SHA1: " + err.Error())
		}

		// Запишите полученный результат в ключ $ns:res:$file
		if _, err = client.Set(ctx, fmt.Sprintf("%s:res:%s", ns, fileName), fileSHA1, 0).Result(); err != nil {
			panic("Unable to set job result: " + err.Error())
		}

		// Добавьте элемент с любым значением в список под ключом $ns:res
		if _, err := client.RPush(ctx, keyResList, fileSHA1).Result(); err != nil {
			panic("Unable to retrieve job result: " + err.Error())
		}

		// С помощью LREM удалите первый найденный (слева направо) элемент $file из списка $ns:job
		if _, err = client.LRem(ctx, keyJobList, -1, fileName).Result(); err != nil {
			return
		}
	}

}

func calculateFileSHA1(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// Создаем новый хеш SHA1
	hash := sha1.New()

	// Копируем содержимое файла в хеш
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	// Получаем хеш в виде байтов
	hashBytes := hash.Sum(nil)

	// Преобразуем в hex-строку
	hashString := fmt.Sprintf("%x", hashBytes)

	return hashString, nil
}
