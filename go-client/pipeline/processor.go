package pipeline

import (
	"strings"
	"sync"

	"goclient/model"
)

// Processor обрабатывает посты через pipeline с fan-out/fan-in
type Processor struct {
	workersCount int
}

// NewProcessor создаёт процессор с указанным количеством воркеров
func NewProcessor(workersCount int) *Processor {
	if workersCount < 1 {
		workersCount = 1
	}
	return &Processor{workersCount: workersCount}
}

// Process запускает pipeline обработки
// Вход: канал с постами
// Выход: канал с обработанными постами
func (p *Processor) Process(input <-chan model.Post) <-chan model.ProcessedPost {
	output := make(chan model.ProcessedPost)

	// Fan-out: несколько воркеров читают из одного канала
	var wg sync.WaitGroup
	for i := 0; i < p.workersCount; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for post := range input {
				output <- p.processOne(post, workerID)
			}
		}(i)
	}

	// Fan-in: закрываем выходной канал когда все воркеры завершатся
	go func() {
		wg.Wait()
		close(output)
	}()

	return output
}

// processOne обрабатывает один пост
func (p *Processor) processOne(post model.Post, workerID int) model.ProcessedPost {
	// Обрезаем заголовок до 50 символов
	shortTitle := post.Title
	if len(shortTitle) > 50 {
		shortTitle = shortTitle[:50] + "..."
	}

	// Считаем слова в теле
	words := strings.Fields(post.Body)
	wordCount := len(words)

	// Берем превью тела (первые 100 символов)
	preview := post.Body
	if len(preview) > 100 {
		preview = preview[:100] + "..."
	}

	return model.ProcessedPost{
		PostID:     post.ID,
		UserID:     post.UserID,
		ShortTitle: shortTitle,
		WordCount:  wordCount,
		Preview:    preview,
	}
}
