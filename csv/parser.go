package csv

import (
	"encoding/csv"
	"fmt"
	"os"
)

func ParseCSV(filePath string, columns []string) ([]map[string]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ';'
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("ParseCSV funkcija bacila na reader-u error: %s", err)
	}

	headers := records[0]

	columnIndexes := map[string]int{}

	for _, wantedColumns := range columns {
		for i, header := range headers {
			if header == wantedColumns {
				columnIndexes[wantedColumns] = i
				break
			}
		}
	}

	var result []map[string]string // Ovo vračam kao rezultat ove funkcije tj. ispravni rezultati.

	for _, row := range records[1:] {
		rowMap := map[string]string{} // objekt

		for name, i := range columnIndexes {
			rowMap[name] = row[i]
		}

		result = append(result, rowMap)
	}

	return result, nil
}
