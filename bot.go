package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// UserData хранит данные о пользователе
type UserData struct {
	Facts  map[string]string `json:"facts"`
	Choice string            `json:"choice,omitempty"`
}

// Persistence хранит все данные пользователей
type Persistence struct {
	Users map[int64]*UserData `json:"users"`
}

// LoadData загружает данные из файла
func LoadData(filename string) (*Persistence, error) {
	data := &Persistence{Users: make(map[int64]*UserData)}
	file, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return data, nil
		}
		return nil, err
	}
	defer file.Close()
	err = json.NewDecoder(file).Decode(data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// SaveData сохраняет данные в файл
func SaveData(filename string, data *Persistence) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// Helper для форматирования данных
func FactsToStr(userData *UserData) string {
	var facts []string
	for k, v := range userData.Facts {
		facts = append(facts, fmt.Sprintf("%s - %s", k, v))
	}
	return "\n" + strings.Join(facts, "\n") + "\n"
}

func main() {
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if botToken == "" {
		log.Fatal("Please set TELEGRAM_BOT_TOKEN environment variable")
	}

	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Panic(err)
	}
	bot.Debug = true
	log.Printf("Authorized on account %s", bot.Self.UserName)

	persistenceFile := "conversationbot.json"
	persistence, err := LoadData(persistenceFile)
	if err != nil {
		log.Fatalf("Failed to load persistence: %v", err)
	}

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	replyKeyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Age"),
			tgbotapi.NewKeyboardButton("Favourite colour"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Number of siblings"),
			tgbotapi.NewKeyboardButton("Something else..."),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Done"),
		),
	)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		chatID := update.Message.Chat.ID
		userData, exists := persistence.Users[chatID]
		if !exists {
			userData = &UserData{Facts: make(map[string]string)}
			persistence.Users[chatID] = userData
		}

		text := update.Message.Text

		switch text {
		case "/start":
			replyText := "Hi! My name is Doctor Botter."
			if len(userData.Facts) > 0 {
				replyText += fmt.Sprintf(" You already told me your %s. Why don't you tell me something more?",
					strings.Join(keys(userData.Facts), ", "))
			} else {
				replyText += " I will hold a more complex conversation with you. Why don't you tell me something about yourself?"
			}
			msg := tgbotapi.NewMessage(chatID, replyText)
			msg.ReplyMarkup = replyKeyboard
			bot.Send(msg)

		case "Age", "Favourite colour", "Number of siblings":
			userData.Choice = text
			replyText := fmt.Sprintf("Your %s? Yes, I would love to hear about that!", text)
			if val, ok := userData.Facts[text]; ok {
				replyText = fmt.Sprintf("Your %s? I already know the following about that: %s", text, val)
			}
			bot.Send(tgbotapi.NewMessage(chatID, replyText))

		case "Something else...":
			userData.Choice = ""
			bot.Send(tgbotapi.NewMessage(chatID, `Alright, please send me the category first, for example "Most impressive skill"`))

		case "Done":
			userData.Choice = ""
			replyText := fmt.Sprintf("I learned these facts about you: %sUntil next time!", FactsToStr(userData))
			msg := tgbotapi.NewMessage(chatID, replyText)
			msg.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
			bot.Send(msg)

		case "/show_data":
			bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("This is what you already told me: %s", FactsToStr(userData))))
		default:
			if userData.Choice != "" {
				userData.Facts[userData.Choice] = strings.ToLower(text)
				replyText := fmt.Sprintf("Neat! Just so you know, this is what you already told me:%sYou can tell me more, or change your opinion on something.",
					FactsToStr(userData))
				msg := tgbotapi.NewMessage(chatID, replyText)
				msg.ReplyMarkup = replyKeyboard
				bot.Send(msg)
				userData.Choice = ""
			} else if userData.Choice == "" && text != "" {
				// Treat as new category
				userData.Choice = text
				bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("Your %s? Yes, I would love to hear about that!", text)))
			}
		}

		// Сохраняем данные после каждого сообщения
		if err := SaveData(persistenceFile, persistence); err != nil {
			log.Printf("Failed to save data: %v", err)
		}
	}
}

func keys(m map[string]string) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}
