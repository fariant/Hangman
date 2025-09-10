package db

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	//"sync"
	_ "github.com/mattn/go-sqlite3"
)

// Данные для подлкючения к ДБ

type User struct {
	id       int
	nickname string
	mode     string
	chatid   int64
	try      int
	rating   int
}

// Регистрируем пользователя
func Add(chatid int64, nickname string) {
	db, err := sql.Open("sqlite3", "./db/an.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	_, err = db.Exec("insert into users (nickname, chatID, mode, try, rating) values ($1, $2, $3, $4, $5)",
		nickname, chatid, "", 5, 1000)
	if err != nil {
		panic(err)
	}
}

// Проверяем есть ли пользователь в базе
func IsUser(chatid int64) (bool, string) {
	db, err := sql.Open("sqlite3", "./db/an.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	rows, _ := db.Query("select * from users where chatid=$1", chatid)
	defer rows.Close()
	var u User
	counter := 0
	for rows.Next() {
		err := rows.Scan(&u.id, &u.nickname, &u.mode, &u.chatid, &u.rating, &u.try)
		if err != nil {
			fmt.Println(err)
			continue
		}
		counter++
	}
	if counter != 0 {
		return true, u.nickname
	} else {
		return false, u.nickname
	}
}

// Проверяем букву и формируем ответ
func Word(chatid int64, text string) string {
	win := true
	var u User
	text = strings.ToUpper(text)
	var msg string
	//Проверяем отправил ли пользователь одну букву
	if len(text) > 2 {
		//Если больше одного символа, то пишем что не подходит
		return "Нужно ввести одну букву"
	} else {
		//Если все хорошо, то продолжаем
		db, err := sql.Open("sqlite3", "./db/an.db")
		if err != nil {
			panic(err)
		}
		defer db.Close()
		db.Exec("insert into play (chatid, letter) values ($1, $2)", chatid, text)
		rows, _ := db.Query("select * from users where chatid=$1", chatid)
		rows1, _ := db.Query("select letter from play where chatid=$1", chatid)
		defer rows.Close()
		defer rows1.Close()
		for rows.Next() {
			err := rows.Scan(&u.id, &u.nickname, &u.mode, &u.chatid, &u.rating, &u.try)
			if err != nil {
				fmt.Println(err)
				continue
			}
		}
		var letters []string
		for rows1.Next() {
			var letter string
			err := rows1.Scan(&letter)
			if err != nil {
				fmt.Println(err)
				continue
			}
			letters = append(letters, letter)
		}
		fmt.Println(letters)
		var re = regexp.MustCompile(`[[:punct:]]|[[:space:]]`)
		u.mode = re.ReplaceAllString(u.mode, "")
		//Смотрим есть данная буква в слове
		//Буква не найдена
		try := true
		for i := 0; i < len(u.mode); i = i + 2 {
			ok := true
			for _, v := range letters {
				if string(u.mode[i:i+2]) == v {
					//Если есть
					msg += " " + v
					ok = false
					//Если наша буква была введенное
					if v == text {
						//То поптыку не отнимаем
						try = false
					}
					break
				}
			}
			if ok {
				msg += " _"
				//Если хоть одной буквы в слове нет, то выиграша нет
				win = false
				if u.try-1 == 0 {
					msg = "Попытки закончились.\nВы не угадали.\nСлово было: " + u.mode
					DeleteLetters(chatid)
					//Отнимаем райтинг
					db.Exec("update users set rating=$1 where chatid=$2", u.rating-5, chatid)
				}
			}
		}
		//Если мы так и не нашли в слове введеную букву, то отнимаем одну попытку
		if try && text != "." && !win {
			u.try -= 1
			db.Exec("update users set try=$1 where chatid=$2", u.try, chatid)
		}
		//Если выиграли
		if win {
			msg += "\nВы угадали слово"
			//Удаляем данные
			DeleteLetters(chatid)
			//Добовляем рейтинг
			db.Exec("update users set rating=$1 where chatid=$2", u.rating+10, chatid)
		}
	}
	msg += fmt.Sprintln("\nУ Вас", u.try, "попыток")
	return msg
}

// Удаляем буквы из бд
func DeleteLetters(chatid int64) {
	db, err := sql.Open("sqlite3", "./db/an.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	_, err = db.Exec("delete from Play where chatid=$1", chatid)
	if err != nil {
		panic(err)
	}
	//Обновляем пользователя
	db.Exec("update users set mode=$1, try=5 where chatid=$2", "", chatid)
}

// Начало игры
func UserPlay(chatid int64) {
	db, err := sql.Open("sqlite3", "./db/words.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	rows, _ := db.Query("select word from words ORDER BY RANDOM() LIMIT 1")
	defer rows.Close()
	var word string
	for rows.Next() {
		err := rows.Scan(&word)
		if err != nil {
			fmt.Println(err)
			continue
		}
	}
	//Кладем юзеру отгадываемое слово
	db1, err := sql.Open("sqlite3", "./db/an.db")
	if err != nil {
		panic(err)
	}
	defer db1.Close()
	_, err = db1.Exec("update users set mode=$1 where chatid=$2", word, chatid)
	if err != nil {
		panic(err)
	}
}

// Играет ли уже игрок
func IsPlay(chatid int64) bool {
	db, err := sql.Open("sqlite3", "./db/an.db")
	if err != nil {
		panic(err)
	}
	rows, _ := db.Query("select * from users where chatid=$1", chatid)
	defer rows.Close()
	var u User
	for rows.Next() {
		err := rows.Scan(&u.id, &u.nickname, &u.mode, &u.chatid, &u.rating, &u.try)
		if err != nil {
			fmt.Println(err)
			continue
		}
	}
	var re = regexp.MustCompile(`[[:punct:]]|[[:space:]]`)
	u.mode = re.ReplaceAllString(u.mode, "")
	if len(u.mode) > 2 {
		return true
	} else {
		return false
	}
}

// Отдаем лидеров
func Lead() string {
	msg := ""
	pos := 1
	db, err := sql.Open("sqlite3", "./db/an.db")
	if err != nil {
		panic(err)
	}
	rows, _ := db.Query("select * from users ORDER BY rating DESC")
	defer db.Close()
	defer rows.Close()
	var u User
	for rows.Next() {
		err := rows.Scan(&u.id, &u.nickname, &u.mode, &u.chatid, &u.rating, &u.try)
		if err != nil {
			fmt.Println(err)
			continue
		}
		msg += fmt.Sprintf("%d. %s %d", pos, u.nickname, u.rating)
		//msg += fmt.Sprintln(pos, ".", u.nickname, u.rating)
		pos++
	}
	return msg
}
