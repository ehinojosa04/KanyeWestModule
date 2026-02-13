package kanyewestmodule

import (
	"fmt"
	"math/rand"
	"os"
	"time"
)

func RandomQuote() {
	rand.Seed(time.Now().UnixNano())

	quotes := []string{
		"I hate when I’m on a flight and I wake up with a water bottle next to me like oh great now I gotta be responsible for this water bottle.",
		"Man … ninjas are kind of cool … I just don’t know any personally.",
		"When someone comes up and says something like ‘I am a god,’ everybody says ‘Who does he think he is?’ I just told you who I thought I was. A god.",
		"I feel so bad for my exes like imagine losing me.",
		"I need new haters. The old ones are starting to like me.",
		"Sometimes I push the door close button on people running towards the elevator. I just need my own elevator sometimes, my 7 floor sanctuary.",
		"To my fans… I can’t finish the album because there’s a bee in the studio.",
		"I need a room full of mirrors so I can be surrounded by winners.",
		"When I sneeze, I bless myself.",
		"If I got any cooler I would freeze to death.",
	}

	i := rand.Intn(len(quotes))

	fmt.Fprint(os.Stdout, "Kanye West once said: ", quotes[i])
}
