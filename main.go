package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

type Name struct {
	person string
	cnt    int
	slovar map[string]string
	hororr []string
	slau   []string
}

func Persen() Name {
	Katya1 := Name{
		person: "Катя:",
		cnt:    0,
		slovar: map[string]string{"привет": "Приветикк)",
			"кто ты?": "я катя. из 17-й. мы же соседи, ты что, не помнишь?",
			"где мы?": "дома. одна. хотя... кто-то опять ходит за стенкой",
			"зачем":   "просто не хочу быть одна этой ночью"},
		hororr: []string{"Мне уже хренови..т", "Милый,мне мерещится или у тебя позади кто-то есть?..", "Ты какой-то странный..", "бебебе..", "кто-то стучит..", "я боюсь тут каждого шороха.."},
		slau:   []string{"Что, что говоришь?", "А ой,ты что-то услышал?...", "Я не раслышала тебя", "я тебя не понимаю", "интересненько"},
	}
	return Katya1
}

func main() {
	Katya := Persen()
	start := bufio.NewScanner(os.Stdin)
	fmt.Println("===========================================")
	fmt.Println("Добро пожаловать в переписку на часах 02:45")
	fmt.Println("Вы Олег и вы попали в этот чат")
	fmt.Println("чтобы выйти напиши пока")
	fmt.Println("===========================================")
	time.Sleep(3 * time.Second)
	fmt.Println("Глава 1 - знакомство")
	fmt.Println("Вы зашли в комнату и увидели Катю")
	time.Sleep(3 * time.Second)
	fmt.Println("Катя вас увидела и не знает кто вы и с вами начинает диалог")
	fmt.Println(Katya.person, "При-привет) Ты кто?")
	for {
		if ok := start.Scan(); !ok {
			fmt.Println("Ошибка ввода")
			return
		}
		text := start.Text()
		if len(text) == 0 {
			fmt.Println("Вы нечего не написали,напишите еще раз!")
			continue
		}
		lower := strings.ToLower(text)
		c, ok := Katya.slovar[lower]
		fmt.Println("Катя печатает...")
		time.Sleep(1 * time.Second)
		if ok {
			if Katya.cnt > 5 {
				horor := rand.Intn(len(Katya.hororr))
				fmt.Println(Katya.person, Katya.hororr[horor])
			} else {
				fmt.Println(Katya.person, c)
			}
			if Katya.cnt >= 1 {
				Katya.cnt--
			}
		} else if lower == "пока" {
			fmt.Println(Katya.person, "Пока,пока")
			break
		} else {
			if Katya.cnt > 5 {
				horor := rand.Intn(len(Katya.hororr))
				fmt.Println(Katya.person, Katya.hororr[horor])
			} else {
				v := rand.Intn(len(Katya.slau))
				fmt.Println(Katya.person, Katya.slau[v])
			}
			if Katya.cnt >= 0 {
				Katya.cnt++
			}
		}
	}
}
