package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"goclient/api"
	"goclient/model"
	"goclient/pipeline"
)

func main() {
	// Парсинг аргументов командной строки
	limit := flag.Int("limit", 10, "Количество постов для обработки")
	workers := flag.Int("workers", 4, "Количество воркеров для fan-out")
	userID := flag.Int("user", 0, "Фильтр по userID (0 = все)")
	flag.Parse()

	// 1. Создаём API-клиент
	apiClient := api.NewClient("https://jsonplaceholder.typicode.com", 0)

	// 2. Получаем данные (этап 1: получение и парсинг)
	posts, err := apiClient.FetchPosts(*limit)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка получения данных: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✓ Получено %d постов\n", len(posts))

	// 3. Создаём канал для передачи постов в pipeline
	inputChan := make(chan model.Post, *limit)

	// 4. Запускаем producer: отправляем посты в канал
	go func() {
		defer close(inputChan)
		for _, post := range posts {
			// Применяем фильтр по userID если задан
			if *userID == 0 || post.UserID == *userID {
				inputChan <- post
			}
		}
	}()

	// 5. Запускаем pipeline с fan-out (этап 2: обработка)
	processor := pipeline.NewProcessor(*workers)
	outputChan := processor.Process(inputChan)

	// 6. Выводим результаты (fan-in: собираем из одного канала)
	fmt.Println("\n📋 Результаты обработки:")
	fmt.Println(strings.Repeat("─", 60))

	count := 0
	for processed := range outputChan {
		count++
		fmt.Printf("\n[#%d] Post ID: %d | User: %d\n", count, processed.PostID, processed.UserID)
		fmt.Printf("   Заголовок: %s\n", processed.ShortTitle)
		fmt.Printf("   Слов в тексте: %d\n", processed.WordCount)
		fmt.Printf("   Превью: %s\n", processed.Preview)
	}

	fmt.Printf("\n✅ Обработано всего: %d постов (воркеров: %d)\n", count, *workers)
}
