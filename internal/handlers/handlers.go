package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HandlerHtml(w http.ResponseWriter, r *http.Request) {
	html, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, "Ошибка при чтении index.html", http.StatusInternalServerError)
		return
	}
	w.Write(html)
}

func HandlerUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Неправильный метод обращения", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "Ошибка парсинга данных", http.StatusInternalServerError)
		return
	}

	file, handler, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Не загружен файл", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}
	out := service.FormatTextOrMorse(string(data))

	fileName := time.Now().UTC().String() + filepath.Ext(handler.Filename)
	fileTyp := ".txt"
	localFileName := fileName + fileTyp

	if err := os.WriteFile(localFileName, []byte(out), 0755); err != nil {
		http.Error(w, "Ошибка создания локального файла", http.StatusInternalServerError)
		return
	}
	w.Write([]byte(out))
}
