package main

import (
	"fmt"
	"os/exec"
	"strings"
)

const containerName = "iqmalr-pedia-backend-postgres-1"

// execSQL runs a SQL command against a database via docker exec.
func execSQL(dbName, sql string) (string, error) {
	cmd := exec.Command("docker", "exec", containerName,
		"psql", "-U", "postgres", "-d", dbName, "-t", "-c", sql)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("sql error on %s: %v\n%s", dbName, err, string(out))
	}
	return string(out), nil
}

// execSQLSilent runs SQL without returning output.
func execSQLSilent(dbName, sql string) error {
	_, err := execSQL(dbName, sql)
	return err
}

// queryRows runs a SQL query and returns rows as [][]string split by separator.
func queryRows(dbName, sql, sep string) ([][]string, error) {
	out, err := execSQL(dbName, sql)
	if err != nil {
		return nil, err
	}

	var rows [][]string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		cols := strings.Split(line, sep)
		for i := range cols {
			cols[i] = strings.TrimSpace(cols[i])
		}
		rows = append(rows, cols)
	}
	return rows, nil
}
