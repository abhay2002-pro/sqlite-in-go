package internal

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

type Statement struct {
	StatementType STATEMENT_TYPE
	RowToInsert   Row
}

type Row struct {
	id       int
	username string
	email    string
}

func NewRow(id int, username string, email string) Row {
	return Row{
		id:       id,
		username: username,
		email:    email,
	}
}

func (row *Row) Serialize(destination []byte) {
	binary.BigEndian.PutUint64(destination[ID_OFFSET:ID_OFFSET+ID_SIZE], uint64(row.id))
	usernameBytes := []byte(row.username)
	emailBytes := []byte(row.email)
	copy(destination[USERNAME_OFFSET:USERNAME_OFFSET+USERNAME_SIZE], usernameBytes)
	copy(destination[EMAIL_OFFSET:EMAIL_OFFSET+EMAIL_SIZE], emailBytes)
}

func (row *Row) Deserialize(source []byte) {
	row.id = int(binary.BigEndian.Uint64(source[ID_OFFSET : ID_OFFSET+ID_SIZE]))

	usernameBytes := source[USERNAME_OFFSET : USERNAME_OFFSET+USERNAME_SIZE]
	row.username = string(bytes.Trim(usernameBytes, "\x00"))

	emailBytes := source[EMAIL_OFFSET : EMAIL_OFFSET+EMAIL_SIZE]
	row.email = string(bytes.Trim(emailBytes, "\x00"))
}

func (row *Row) ToString() string {
	return fmt.Sprintf("%d %s %s\n", row.id, row.username, row.email)
}

type Pager struct {
	file       os.File
	fileLength int64
	pages      [TABLE_MAX_PAGES][]byte
}

type Table struct {
	Pager     *Pager
	numOfRows uint
}

func DBOpen(fileName string) *Table {
	return &Table{
		numOfRows: 0,
		Pager:     PagerOpen(fileName),
	}
}

func PagerOpen(filename string) *Pager {
	file, err := os.OpenFile(
		filename,
		os.O_RDWR|os.O_CREATE,
		0600,
	)
	if err != nil {
		fmt.Printf("Unable to open file: %v\n", err)
		os.Exit(1)
	}

	info, err := file.Stat()
	if err != nil {
		fmt.Printf("Unable to get file stats: %v\n", err)
		file.Close()
		os.Exit(1)
	}

	return &Pager{
		file:       *file,
		fileLength: info.Size(),
		pages:      [TABLE_MAX_PAGES][]byte{},
	}
}

func (p *Pager) GetPage(w io.Writer, pageNum uint) []byte {
	if pageNum >= TABLE_MAX_PAGES {
		fmt.Fprintf(w, "Tried to fetch page number out of bounds. %d > %d\n", pageNum, TABLE_MAX_PAGES)
		os.Exit(1)
	}
	if p.pages[pageNum] == nil {
		page := make([]byte, PAGE_SIZE)

		numPages := p.fileLength / int64(PAGE_SIZE)
		if p.fileLength%int64(PAGE_SIZE) != 0 {
			numPages++
		}

		// Load page from disk if it exists
		if len(page) <= int(numPages) {
			_, err := p.file.Seek(int64(pageNum*PAGE_SIZE), io.SeekStart)
			if err != nil {
				fmt.Fprintf(w, "Error seeking: %v\n", err)
				os.Exit(1)
			}

			bytesRead, err := p.file.Read(page)
			if err != nil {
				fmt.Fprintf(w, "Error reading file: %v\n", err)
				os.Exit(1)
			}

			if bytesRead < int(PAGE_SIZE) {
				// if the page was partial, pad remaining bytes with zeros
				for i := bytesRead; i < int(PAGE_SIZE); i++ {
					page[i] = 0
				}
			}
		}

		p.pages[pageNum] = page
	}
	return p.pages[pageNum]
}

func (p *Pager) FlushPage(w io.Writer, pageNum uint, size int) {
	if pageNum >= TABLE_MAX_PAGES {
		fmt.Fprintf(w, "Tried to flush page number out of bounds. %d >= %d\n", pageNum, TABLE_MAX_PAGES)
		os.Exit(1)
	}

	page := p.pages[pageNum]
	if page == nil {
		fmt.Fprintln(w, "Tried to flush nil page")
		os.Exit(1)
	}

	// Seek to the correct offset in file
	_, err := p.file.Seek(int64(pageNum*PAGE_SIZE), io.SeekStart)
	if err != nil {
		fmt.Fprintf(w, "Error seeking: %v\n", err)
		os.Exit(1)
	}

	// Write exactly `size` bytes from this page
	bytesWritten, err := p.file.Write(page[:size])
	if err != nil {
		fmt.Fprintf(w, "Error writing: %v\n", err)
		os.Exit(1)
	}

	if bytesWritten < size {
		fmt.Fprintf(w, "Partial write: expected %d, wrote %d\n", size, bytesWritten)
		os.Exit(1)
	}
}

func (table *Table) rowSlot(w io.Writer, rowNum uint) []byte {
	pageNum := rowNum / ROWS_PER_PAGE
	if table.Pager.pages[pageNum] == nil {
		table.Pager.pages[pageNum] = make([]byte, PAGE_SIZE)
	}
	page := table.Pager.GetPage(w, pageNum)
	rowOffset := rowNum % ROWS_PER_PAGE
	byteOffset := rowOffset * ROW_SIZE

	return page[byteOffset : byteOffset+ROW_SIZE]
}

func (t *Table) Insert(w io.Writer, row Row) EXECUTE_RESULT {
	if t.numOfRows == TABLE_MAX_ROWS {
		return EXECUTE_RESULT_FULL
	}

	destination := t.rowSlot(w, t.numOfRows)
	row.Serialize(destination)

	t.numOfRows++
	return EXECUTE_RESULT_SUCCESS
}

func (t *Table) AllRows(w io.Writer) []Row {
	rows := make([]Row, 0)
	for i := uint(0); i < t.numOfRows; i++ {
		source := t.rowSlot(w, i)

		var row Row
		row.Deserialize(source)
		rows = append(rows, row)
	}
	return rows
}
