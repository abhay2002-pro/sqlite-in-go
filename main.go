package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/abhayray2002-pro/sqlite/internal"
)

func printPrompt(w io.Writer) {
	fmt.Fprint(w, "db > ")
}

func doMetaCommand(input string) internal.META_COMMAND_RESULT {
	if input == ".exit" {
		os.Exit(0)
		return internal.META_COMMAND_RESULT_SUCCESS
	}
	return internal.META_COMMAND_UNRECOGNISED_COMMAND
}

func prepareStatement(input string, statement *internal.Statement) internal.PREPARE_STATEMENT_RESULT {
	switch {
	case strings.HasPrefix(input, "SELECT"):
		statement.StatementType = internal.SELECT
		return internal.PREPARE_STATEMENT_RESULT_SUCCESS

	case strings.HasPrefix(input, "INSERT"):
		statement.StatementType = internal.INSERT
		splittedInput := strings.Fields(input)
		if len(splittedInput) < 4 {
			return internal.PREPARE_STATEMENT_SYNTAX_ERROR
		}
		id, err := strconv.Atoi(splittedInput[1])
		if err != nil {
			return internal.PREPARE_STATEMENT_SYNTAX_ERROR
		}
		if id < 0 {
			return internal.PREPARE_STATEMENT_NEGATIVE_ID
		}
		statement.RowToInsert = internal.NewRow(id, splittedInput[2], splittedInput[3])
		return internal.PREPARE_STATEMENT_RESULT_SUCCESS
	}
	return internal.PREPARE_STATEMENT_UNRECOGNISED
}

func executeInsert(w io.Writer, table *internal.Table, row internal.Row) internal.EXECUTE_RESULT {
	return table.Insert(w, row)
}

func executeSelect(w io.Writer, table *internal.Table) internal.EXECUTE_RESULT {
	rows := table.AllRows(w)
	for _, row := range rows {
		fmt.Fprint(w, row.ToString())
	}
	return internal.EXECUTE_RESULT_SUCCESS
}

func executeStatement(w io.Writer, table *internal.Table, statement internal.Statement) internal.EXECUTE_RESULT {
	switch statement.StatementType {
	case internal.INSERT:
		return executeInsert(w, table, statement.RowToInsert)
	case internal.SELECT:
		return executeSelect(w, table)
	}
	return internal.EXECUTE_UNKNOWN_COMMAND
}

func RunRepl(r io.Reader, w io.Writer) {
	reader := bufio.NewReader(r)
	tb := internal.DBOpen("database_sqlite")
	for {
		printPrompt(w)
		input, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		if input[0] == '.' {
			switch doMetaCommand(input) {
			case internal.META_COMMAND_RESULT_SUCCESS:
				continue
			case internal.META_COMMAND_UNRECOGNISED_COMMAND:
				fmt.Fprintf(w, "Unrecognized input: %s\n", input)
			}
			continue
		}

		var statement internal.Statement
		switch prepareStatement(input, &statement) {
		case internal.PREPARE_STATEMENT_RESULT_SUCCESS:
		case internal.PREPARE_STATEMENT_SYNTAX_ERROR:
			fmt.Fprintln(w, "Syntax error. Could not parse statement.")
			continue
		case internal.PREPARE_STATEMENT_UNRECOGNISED:
			fmt.Fprintf(w, "Unrecognized keyword at start of '%s'.\n", input)
			continue
		case internal.PREPARE_STATEMENT_NEGATIVE_ID:
			fmt.Fprintln(w, "ID must be a positive integer.")
			continue
		}

		switch executeStatement(w, tb, statement) {
		case internal.EXECUTE_RESULT_SUCCESS:
			fmt.Fprintln(w, "Executed.")
		case internal.EXECUTE_RESULT_FULL:
			fmt.Fprintln(w, "Error: Table full.")
		}
	}
}

func main() {
	RunRepl(os.Stdin, os.Stdout)
}
