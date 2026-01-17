package main

import (
	"fmt"
)

func main() {

	past := 1
    yuqori := 100
	
	
	for {
		orta := (past + yuqori) / 2
		fmt.Println("sening soning:", orta, "mi?")

		var javob string
		fmt.Scanln(&javob)

		if javob == "="{
			fmt.Println("topdim")
			break
		} else if javob == ">"{
			past = orta + 1
		} else if javob == "<"{
			yuqori = orta -1
		} else {
			fmt.Println("faqat <,>,= yoz")
		}
	}
		
	}

