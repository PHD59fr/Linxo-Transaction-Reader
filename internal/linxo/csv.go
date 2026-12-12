package linxo

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"unicode/utf16"

	"linxo-reader/models"
)

// ParseTransactions decodes a UTF-16LE CSV blob into Transaction records.
func ParseTransactions(csvData []byte) ([]models.Transaction, error) {
	text := decodeUTF16LE(csvData)

	records, err := parseTabSeparated(text)
	if err != nil {
		return nil, fmt.Errorf("parse CSV: %w", err)
	}
	if len(records) == 0 {
		return nil, errors.New("CSV is empty")
	}

	header := records[0]
	colIdx := buildColumnIndex(header)

	dateCol := findColumn(colIdx, "date")
	labelCol := findColumn(colIdx, "libellé", "libelle")
	catCol := findColumn(colIdx, "catégor", "categor")
	amountCol := findColumn(colIdx, "montant")
	noteCol := findColumn(colIdx, "notes", "note")
	accountCol := findColumn(colIdx, "nom du compte")
	connectionCol := findColumn(colIdx, "nom de la connexion")
	chequeCol := findColumn(colIdx, "chèque", "cheque")
	labelsCol := findColumn(colIdx, "labels")

	if dateCol < 0 || labelCol < 0 || amountCol < 0 {
		return nil, fmt.Errorf("unexpected CSV header %.100q: date, label and amount columns are required", header)
	}

	rows := []models.Transaction{} // encodes as [] rather than null
	skipped := 0
	for _, rec := range records[1:] {
		if len(rec) < 3 {
			skipped++
			continue
		}
		label := getColValue(rec, labelCol)
		if label == "" {
			skipped++
			continue
		}
		rows = append(rows, models.Transaction{
			From:         label,
			Category:     getColValue(rec, catCol),
			Amount:       getColValue(rec, amountCol),
			Date:         getColValue(rec, dateCol),
			Note:         getColValue(rec, noteCol),
			Account:      getColValue(rec, accountCol),
			Connection:   getColValue(rec, connectionCol),
			ChequeNumber: getColValue(rec, chequeCol),
			Labels:       getColValue(rec, labelsCol),
		})
	}

	if skipped > 0 {
		log.Printf("warning: skipped %d incomplete CSV rows", skipped)
	}
	// Rows that were all rejected point to a broken export, not an empty one.
	if len(rows) == 0 && skipped > 0 {
		return nil, errors.New("no transactions found")
	}
	assignIDs(rows)
	return rows, nil
}

// assignIDs derives an ID from what identifies an operation, as the export has
// none. Operations sharing all of it are numbered in order of appearance, so
// each keeps its own ID. Category and note are left out: users edit them.
func assignIDs(rows []models.Transaction) {
	seen := make(map[string]int, len(rows))
	for i := range rows {
		t := &rows[i]
		key := strings.Join([]string{t.Connection, t.Account, t.Date, t.From, t.Amount}, "\x00")
		seen[key]++
		sum := sha256.Sum256([]byte(key + "\x00" + strconv.Itoa(seen[key])))
		t.ID = hex.EncodeToString(sum[:16])
	}
}

func decodeUTF16LE(data []byte) string {
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
		data = data[2:]
	}
	u16 := make([]uint16, len(data)/2)
	for i := range u16 {
		u16[i] = uint16(data[i*2]) | uint16(data[i*2+1])<<8
	}
	return string(utf16.Decode(u16))
}

func parseTabSeparated(text string) ([][]string, error) {
	r := csv.NewReader(strings.NewReader(text))
	r.Comma = '\t'
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}

	// A stray quote makes the CSV reader merge the following cells and rows
	// into one field. A tab inside a field reveals it.
	for _, rec := range records {
		for _, field := range rec {
			if strings.Contains(field, "\t") {
				log.Println("warning: unbalanced quote in CSV, reading it line by line")
				return splitLines(text), nil
			}
		}
	}
	return records, nil
}

// splitLines reads tab-separated text without giving quotes a multi-line meaning.
func splitLines(text string) [][]string {
	var records [][]string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		for i, f := range fields {
			if len(f) >= 2 && strings.HasPrefix(f, `"`) && strings.HasSuffix(f, `"`) {
				fields[i] = strings.ReplaceAll(f[1:len(f)-1], `""`, `"`)
			}
		}
		records = append(records, fields)
	}
	return records
}

func buildColumnIndex(header []string) map[string]int {
	idx := make(map[string]int, len(header))
	for i, h := range header {
		idx[strings.ToLower(strings.TrimSpace(h))] = i
	}
	return idx
}

func findColumn(colMap map[string]int, names ...string) int {
	for _, name := range names {
		for col, idx := range colMap {
			if strings.Contains(col, name) {
				return idx
			}
		}
	}
	return -1
}

func getColValue(rec []string, idx int) string {
	if idx < 0 || idx >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[idx])
}
