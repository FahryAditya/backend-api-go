package pkg

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ParsedStudent holds a parsed student row from an Excel file.
type ParsedStudent struct {
	Nama  string `json:"nama"`
	Kelas string `json:"kelas"`
}

func decodeBase64Payload(raw string) ([]byte, error) {
	clean := raw
	if idx := strings.LastIndex(clean, ","); idx != -1 {
		clean = clean[idx+1:]
	}
	clean = strings.TrimSpace(clean)
	if clean == "" {
		return nil, errors.New("file base64 kosong")
	}
	return base64.StdEncoding.DecodeString(clean)
}

var (
	rxOnlyNum   = regexp.MustCompile(`^\d{1,4}\.?$`)
	rxIgnoreNam = regexp.MustCompile(`(?i)^(no\.?|nama(\s+lengkap|\s+siswa)?|total|jumlah)$`)
	rxIgnoreKls = regexp.MustCompile(`(?i)^(kelas|rombel|total|jumlah)$`)
)

// ParseExcelStudents parses an .xlsx base64 payload into a slice of {nama, kelas}.
func ParseExcelStudents(fileBase64 string) ([]ParsedStudent, error) {
	buf, err := decodeBase64Payload(fileBase64)
	if err != nil {
		return nil, fmt.Errorf("file Excel tidak valid: %w", err)
	}

	f, err := excelize.OpenReader(bytes.NewReader(buf))
	if err != nil {
		return nil, fmt.Errorf("gagal membaca workbook Excel: %w", err)
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("worksheet Excel kosong")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("gagal membaca baris Excel: %w", err)
	}

	namaIdx, kelasIdx := 0, 1
	headerDetected := false
	headerRow := -1
	parsed := make([]ParsedStudent, 0, len(rows))

	for rIdx, row := range rows {
		if !headerDetected && rIdx < 5 {
			foundNama, foundKelas := -1, -1
			for cIdx, cell := range row {
				low := strings.ToLower(strings.TrimSpace(cell))
				if low == "nama" || strings.Contains(low, "nama siswa") || strings.Contains(low, "nama lengkap") {
					foundNama = cIdx
				}
				if low == "kelas" || strings.Contains(low, "kelas") || strings.Contains(low, "rombel") {
					foundKelas = cIdx
				}
			}
			if foundNama != -1 || foundKelas != -1 {
				headerDetected = true
				headerRow = rIdx
				if foundNama != -1 {
					namaIdx = foundNama
				}
				if foundKelas != -1 {
					kelasIdx = foundKelas
				} else if foundNama != -1 {
					kelasIdx = foundNama + 1
				}
				continue
			}

			if len(row) >= 3 && rxOnlyNum.MatchString(strings.TrimSpace(row[0])) && strings.TrimSpace(row[1]) != "" && strings.TrimSpace(row[2]) != "" {
				namaIdx = 1
				kelasIdx = 2
			}
		}

		if headerDetected && rIdx <= headerRow {
			continue
		}

		var nama, kelas string
		if namaIdx < len(row) {
			nama = strings.TrimSpace(row[namaIdx])
		}
		if kelasIdx < len(row) {
			kelas = strings.TrimSpace(row[kelasIdx])
		}

		if nama != "" && kelas != "" &&
			!rxOnlyNum.MatchString(nama) &&
			!rxIgnoreNam.MatchString(nama) &&
			!rxIgnoreKls.MatchString(kelas) {
			parsed = append(parsed, ParsedStudent{Nama: nama, Kelas: kelas})
		}
	}

	return parsed, nil
}

// ParsedWordOption represents an option extracted from a Word document.
type ParsedWordOption struct {
	Label     string `json:"label"`
	Teks      string `json:"text"`
	IsCorrect bool   `json:"isCorrect"`
}

// ParsedWordQuestion represents a question extracted from a Word document.
type ParsedWordQuestion struct {
	Number       int                `json:"number"`
	Stimulus     string             `json:"stimulus"`
	QuestionText string             `json:"questionText"`
	FullText     string             `json:"fullText"`
	Options      []ParsedWordOption `json:"options"`
	CorrectLabel string             `json:"correctLabel"`
	Points       float64            `json:"points"`
}

// WordParseResult matches the frontend's expected parse-word response payload.
type WordParseResult struct {
	ExtractedText  string               `json:"extractedText"`
	Questions      []ParsedWordQuestion `json:"questions"`
	AnswerKeyCount int                  `json:"answerKeyCount"`
	Warnings       []string             `json:"warnings"`
}

// ExtractTextFromDocxBase64 extracts structured plain text from a .docx base64 file.
func ExtractTextFromDocxBase64(fileBase64 string) (string, error) {
	buf, err := decodeBase64Payload(fileBase64)
	if err != nil {
		return "", fmt.Errorf("file Word (.docx) tidak valid: %w", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
	if err != nil {
		return "", errors.New("file bukan dokumen .docx yang valid")
	}

	var docFile *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			docFile = f
			break
		}
	}
	if docFile == nil {
		return "", errors.New("word/document.xml tidak ditemukan di dalam .docx")
	}

	rc, err := docFile.Open()
	if err != nil {
		return "", err
	}
	defer func() { _ = rc.Close() }()

	xmlBytes, err := io.ReadAll(rc)
	if err != nil {
		return "", err
	}

	decoder := xml.NewDecoder(bytes.NewReader(xmlBytes))
	var lines []string
	var cur strings.Builder
	inText := false
	inTable := false

	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}

		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "t":
				inText = true
			case "tr":
				inTable = true
				cur.Reset()
			case "br":
				cur.WriteByte('\n')
			case "tab":
				cur.WriteByte(' ')
			}
		case xml.EndElement:
			switch el.Name.Local {
			case "t":
				inText = false
			case "tc":
				if inTable {
					cur.WriteString(" | ")
				}
			case "tr":
				inTable = false
				if line := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(cur.String()), "|")); line != "" {
					lines = append(lines, line)
				}
				cur.Reset()
			case "p":
				if !inTable {
					if line := strings.TrimSpace(cur.String()); line != "" {
						lines = append(lines, line)
					}
					cur.Reset()
				} else {
					cur.WriteByte(' ')
				}
			}
		case xml.CharData:
			if inText {
				cur.Write(el)
			}
		}
	}

	return strings.Join(lines, "\n"), nil
}

var (
	rxQuestionStart = regexp.MustCompile(`^(\d{1,3})[.)]\s+(.+)$`)
	rxOptionStart   = regexp.MustCompile(`^([A-Ea-e])[.)]\s+(.+)$`)
	rxInlineKey     = regexp.MustCompile(`(?i)^(?:kunci|jawaban)\s*[:=]\s*([A-Ea-e])$`)
	rxKeyPair       = regexp.MustCompile(`(?i)^(\d{1,3})[.):\s]+([A-Ea-e])$`)
)

// ParseWordQuestions parses numbered multiple-choice questions and answer keys from text.
func ParseWordQuestions(text string, defaultPoints float64) WordParseResult {
	if defaultPoints <= 0 {
		defaultPoints = 1
	}

	rawLines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	answerKeys := make(map[int]string)
	inKeySection := false

	for _, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.Contains(strings.ToUpper(line), "KUNCI JAWABAN") {
			inKeySection = true
			continue
		}
		if inKeySection {
			if m := rxKeyPair.FindStringSubmatch(line); len(m) == 3 {
				if num, err := strconv.Atoi(m[1]); err == nil {
					answerKeys[num] = strings.ToUpper(m[2])
				}
			}
			if strings.Contains(line, "|") {
				cells := strings.Split(line, "|")
				for i := 0; i < len(cells)-1; i++ {
					cNum := strings.TrimSpace(cells[i])
					if num, err := strconv.Atoi(cNum); err == nil {
						for j := i + 1; j < len(cells) && j <= i+3; j++ {
							cAns := strings.TrimSpace(cells[j])
							if len(cAns) == 1 && strings.ContainsAny(strings.ToUpper(cAns), "ABCDE") {
								answerKeys[num] = strings.ToUpper(cAns)
								i = j
								break
							}
						}
					}
				}
			}
		}
	}

	var questions []ParsedWordQuestion
	var current *ParsedWordQuestion
	var warnings []string

	flushCurrent := func() {
		if current == nil {
			return
		}
		if current.CorrectLabel == "" {
			if k, ok := answerKeys[current.Number]; ok {
				current.CorrectLabel = k
			}
		}
		for i := range current.Options {
			if current.Options[i].Label == current.CorrectLabel {
				current.Options[i].IsCorrect = true
			}
		}
		if len(current.Options) >= 2 {
			questions = append(questions, *current)
		} else {
			warnings = append(warnings, fmt.Sprintf("Soal nomor %d dilewati (pilihan jawaban kurang dari 2).", current.Number))
		}
		current = nil
	}

	for _, raw := range rawLines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.Contains(strings.ToUpper(line), "KUNCI JAWABAN") {
			if strings.Contains(strings.ToUpper(line), "KUNCI JAWABAN") {
				break
			}
			continue
		}

		if m := rxInlineKey.FindStringSubmatch(line); len(m) == 2 && current != nil {
			current.CorrectLabel = strings.ToUpper(m[1])
			continue
		}

		if m := rxOptionStart.FindStringSubmatch(line); len(m) == 3 && current != nil {
			lbl := strings.ToUpper(m[1])
			optText := strings.TrimSpace(m[2])
			isCorrect := false
			if strings.HasPrefix(optText, "*") {
				isCorrect = true
				optText = strings.TrimSpace(strings.TrimPrefix(optText, "*"))
				current.CorrectLabel = lbl
			}
			current.Options = append(current.Options, ParsedWordOption{
				Label:     lbl,
				Teks:      optText,
				IsCorrect: isCorrect,
			})
			continue
		}

		if m := rxQuestionStart.FindStringSubmatch(line); len(m) == 3 {
			num, _ := strconv.Atoi(m[1])
			flushCurrent()
			qText := strings.TrimSpace(m[2])
			current = &ParsedWordQuestion{
				Number:       num,
				QuestionText: qText,
				FullText:     qText,
				Points:       defaultPoints,
			}
			continue
		}

		if current != nil && len(current.Options) == 0 {
			current.QuestionText += "\n" + line
			current.FullText = current.QuestionText
		}
	}
	flushCurrent()

	return WordParseResult{
		ExtractedText:  text,
		Questions:      questions,
		AnswerKeyCount: len(answerKeys),
		Warnings:       warnings,
	}
}
