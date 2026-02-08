package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Lesson struct {
	Num string
	//Time    string
	Subject string
	Room    string
}

func main() {
	token := os.Getenv("BOT_TOKEN")

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Бот запущен:", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		switch update.Message.Command() {
		case "start":
			keyboard := tgbotapi.NewReplyKeyboard(
				tgbotapi.NewKeyboardButtonRow(
					tgbotapi.NewKeyboardButton("📅 Расписание на завтра"),
				),
			)

			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Нажми кнопку ниже 👇")
			msg.ReplyMarkup = keyboard
			bot.Send(msg)

		case "tomorrow":
			result, err := fetchSchedule()
			if err != nil {
				bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка получения расписания"))
				continue
			}

			if len(result) > 3900 {
				result = result[:3900] + "…"
			}

			html, _ := fetchSchedule()
			lessons := parseScheduleHTML(html)
			fmt.Println(lessons)
			text := formatTable(lessons, "Санкова А.В.", tomorrowString())

			msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
			msg.ParseMode = "Markdown"
			bot.Send(msg)
		}

		if update.Message.Text == "📅 Расписание на завтра" || update.Message.Command() == "schedule" {
			html, err := fetchSchedule()
			if err != nil {
				bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка получения расписания"))
				continue
			}
			lessons := parseScheduleHTML(html)
			text := formatTable(lessons, "Санкова А.В.", tomorrowString())

			msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
			msg.ParseMode = "Markdown"
			bot.Send(msg)
		}
	}
}

func fetchSchedule() (string, error) {
	form := url.Values{}
	form.Set("type", "2")
	form.Set("data", tomorrowString())
	form.Set("id", "Санкова А.В.")

	req, err := http.NewRequest("POST", "https://www.uc.osu.ru/generate_data.php", bytes.NewBufferString(form.Encode()))
	if err != nil {
		return "", err
	}

	// Заголовки как у браузера
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9,ru-RU;q=0.8,ru;q=0.7")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("Origin", "https://www.uc.osu.ru")
	req.Header.Set("Referer", "https://www.uc.osu.ru/asd.php")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/144.0.0.0 Safari/537.36")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("sec-ch-ua", `"Not(A:Brand";v="8", "Chromium";v="144", "Google Chrome";v="144"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"Windows"`)

	// Cookie
	req.Header.Set("Cookie", "type_user=2; name=%u0421%u0430%u043D%u043A%u043E%u0432%u0430%20%u0410.%u0412.")

	client := &http.Client{}
	resp, err := client.Do(req)
	fmt.Println(resp, err)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	return string(body), nil
}

func parseScheduleHTML(html string) []Lesson {
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))
	var lessons []Lesson

	doc.Find("tr").Each(func(i int, s *goquery.Selection) {
		cells := s.Find("td")
		if cells.Length() >= 3 {
			lessons = append(lessons, Lesson{
				Num: strings.TrimSpace(cells.Eq(0).Text()),
				//Time:    strings.TrimSpace(cells.Eq(1).Text()),
				Subject: strings.TrimSpace(cells.Eq(1).Text()),
				Room:    strings.TrimSpace(cells.Eq(2).Text()),
			})
		}
	})

	return lessons
}

func formatTable(lessons []Lesson, name, date string) string {
	var b strings.Builder

	b.WriteString("📅 *Расписание — " + date + "*\n")
	b.WriteString("👤 *" + name + "*\n\n")
	b.WriteString("```\n")
	b.WriteString("№ | Аудитория - Предмет \n")
	b.WriteString("--+-----------+----------\n")

	for _, l := range lessons {
		fmt.Fprintf(&b, "%-2s| %-9s - %-10s\n", l.Num, l.Room, l.Subject)
	}

	b.WriteString("```\n")
	return b.String()
}

func tomorrowString() string {
	return time.Now().AddDate(0, 0, 1).Format("02-01-2006")
}
