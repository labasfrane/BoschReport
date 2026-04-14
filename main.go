package main

import (
	"boschreport/config"
	"boschreport/csv"
	"boschreport/db"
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

	rows, err := csv.ParseCSV(config.OutputPath, []string{"Kompanija", "Naziv", "OIB"})
	if err != nil {
		fmt.Println("CSV error:", err)
		return
	}

	//fmt.Println("Parsed rows:", rows)

	err = db.ImportData(config, rows)
	if err != nil {
		fmt.Println("DB error:", err)
		return
	}

}
