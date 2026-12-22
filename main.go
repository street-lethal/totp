package main

import (
	"fmt"
	"time"
	"totp/src"
)

func main() {
	secrets, err := src.LoadFromFile("./data/secrets.json")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("現在: %02d秒\n", time.Now().Second())

	for _, secret := range *secrets {
		fmt.Println()
		bin, err := secret.Base32()
		if err != nil {
			fmt.Println(err)
			return
		}

		totp := src.NewTOTP()
		fmt.Printf("%s: %s\n", secret.Service, secret.User)
		fmt.Println(totp.Calc(bin))
	}
}
