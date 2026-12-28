package main

import (
	"bufio"
	"dacode/name"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	defer fmt.Println("==== - Чат закрыт - ====")
	Katya := name.Persen()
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
	fmt.Println(Katya.Person, "При-привет) Ты кто?")
	for {
		if Katya.Cnt >= 10 {
			fmt.Println(Katya.Person, "Все ты меня надоел уходи, пока")
			break
		}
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
			fmt.Println(Katya.Person, "пока-пока..")
			break
		}
		answer := Katya.Routh(lower)
		fmt.Println(Katya.Person, answer)
		fmt.Println("счетчик", Katya.Cnt)

	}
}
