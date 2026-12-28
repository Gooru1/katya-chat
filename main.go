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

func (n *Name) Routh(govorit string) string {
	answer := ""
	c, ok := n.slovar[govorit]
	if ok {
		if n.cnt >= 1 {
			n.cnt--
		}
		if n.cnt >= 5 {
			horor := rand.Intn(len(n.hororr))
			answer = n.hororr[horor]
			return answer
		} else {
			answer = c
			return answer
		}
	} else {
		if n.cnt >= 0 {
			n.cnt++
		}
		if n.cnt > 5 {
			horor := rand.Intn(len(n.hororr))
			answer = n.hororr[horor]
			return answer
		} else {
			v := rand.Intn(len(n.slau))
			answer = n.slau[v]
			return answer
		}

	}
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
		fmt.Println("Катя печатает...")
		time.Sleep(1 * time.Second)
		if lower == "пока" {
			fmt.Println(Katya.person, "пока-пока..")
			break
		}
		answer := Katya.Routh(lower)
		fmt.Println(Katya.person, answer)
		fmt.Println("счетчик", Katya.cnt)

	}
}
