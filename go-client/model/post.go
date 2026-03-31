package model

// Post - структура ответа от API
type Post struct {
	UserID int    `json:"userId"`
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

// ProcessedPost - обработанный пост для вывода
type ProcessedPost struct {
	PostID     int    `json:"post_id"`
	UserID     int    `json:"user_id"`
	ShortTitle string `json:"short_title"` // Заголовок ≤ 50 символов
	WordCount  int    `json:"word_count"`  // Количество слов в теле
	Preview    string `json:"preview"`     // Первые 100 символов тела
}
