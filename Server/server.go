package server

import (
	"fmt"
	"log"

	db "Hangman/Db"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
)

func Init() {
	bot, err := tgbotapi.NewBotAPI("YOUR BOT API")
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = false

	log.Printf("Authorized on account %s", bot.Self.UserName)

	//Обработка команд бота
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates, _ := bot.GetUpdatesChan(u)
	for update := range updates {
		if update.Message.IsCommand() {
			switch update.Message.Command() {
			case "start":
				start(bot, update)
			case "play":
				play(bot, update)
			case "leaders":
				leaders(bot, update)
			default:
				continue
			}
		} else {
			text(bot, update)
		}
	}
}

// Если отправляет функцию старт
func start(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	//Запрос к БД если данный пользователь уже играл
	t, nick := db.IsUser(update.Message.Chat.ID)
	//Если уже играл, то выдаем его ник
	if t {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintln("Вы уже зарегистрированы. Ваш ник", nick))
		bot.Send(msg)
		//Если нет, предлагаем придумать ник
	} else {
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Введите Ваш никнейм, максимум 15 символов.")
		bot.Send(msg)
	}
}

// Если пользователь присылает просто текст
func text(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	//Проверяем зарегистрирован ли пользователь
	t, _ := db.IsUser(update.Message.Chat.ID)
	if t {
		//Если да, то проверяем играет ли он уже
		if db.IsPlay(update.Message.Chat.ID) {
			//Если играет проверяем букву и направляем ответ
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, db.Word(update.Message.Chat.ID, update.Message.Text))
			bot.Send(msg)
		} else {
			//Если нет, то предлагаем играть
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Для начала игры выберите Играть")
			bot.Send(msg)
		}
	} else {
		//Если нет, то регистируем и отправлеям его ник
		//Проверяем длину никнейма
		if len(update.Message.Text) > 15 {
			//Если ник, слишком длинный, то не даем регистрироваться
			bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Никнейм слишком длинный!"))
		} else {
			//Регистрируем пользователя
			db.Add(update.Message.Chat.ID, update.Message.Text)
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, fmt.Sprintln("Ваш Никнейм: ", update.Message.Text))
			bot.Send(msg)
		}
	}
}

// Если отправляет функцию Играть
func play(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	//Проверяем играет ли игрок
	if db.IsPlay(update.Message.Chat.ID) {
		//Если игра уже начата надо отгодать слово до конца
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Игра уже начата. Отправьте букву.")
		bot.Send(msg)
	} else {
		//Если нет, то начинае новую игру
		db.UserPlay(update.Message.Chat.ID)
		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Начало игры\n"+db.Word(update.Message.Chat.ID, "."))
		bot.Send(msg)
	}

}

// Вывод таблицы лидеров
func leaders(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Таблица лидеров:\n"+db.Lead())
	bot.Send(msg)
}
