package name

import "math/rand"

type Name struct {
	Person string
	Cnt    int
	slovar map[string]string
	hororr []string
	slau   []string
}

func Persen() Name {
	Katya1 := Name{
		Person: "Катя:",
		Cnt:    0,
		slovar: map[string]string{"привет": "Приветикк)",
			"кто ты?": "я катя. из 17-й. мы же соседи, ты что, не помнишь?",
			"где мы?": "дома. одна. хотя... кто-то опять ходит за стенкой",
			"зачем":   "просто не хочу быть одна этой ночью"},
		hororr: []string{"Мне уже хренови..т", "Милый,мне мерещится или у тебя позади кто-то есть?..", "Ты какой-то странный..", "бебебе..", "кто-то стучит..", "я боюсь тут каждого шороха.."},
		slau:   []string{"Что, что говоришь?", "А ой,ты что-то услышал?...", "Я не раслышала тебя", "я тебя не понимаю", "интересненько"},
	}
	return Katya1
}
func (n *Name) Routh(govorit string) string { // звезда это указатель благодаря ей мы не даем копию, а оригинал мы указываем. на то что есть
	answer := ""
	c, ok := n.slovar[govorit]
	if ok {
		if n.Cnt >= 1 {
			n.Cnt--
		}
		if n.Cnt >= 5 {
			horor := rand.Intn(len(n.hororr))
			answer = n.hororr[horor]
			return answer
		} else {
			answer = c
			return answer
		}
	} else {
		if n.Cnt >= 0 {
			n.Cnt++
		}
		if n.Cnt >= 5 {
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
