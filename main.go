package main

import (
	"boschreport/config"
	"boschreport/email"
	"fmt"
)

func main() {
	fmt.Println("Bosch report starting...")

	config, err := config.Load("config.json")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Trying connection to:", config.IMAPHost)
	//return fmtconfig.Username

	err = email.FetchCSVAttachment(config)
	if err != nil {
		fmt.Println("Error", err)
		return
	}

	fmt.Println("CSV saved to:", config.OutputPath)
}
