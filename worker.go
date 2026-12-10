package main

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

type request struct {
	DSN       string `json:"dsn"`
	Operation string `json:"operation"`
	Statement string `json:"statement"`
	Params    []any  `json:"params"`
}

func run(r request) (any, error) {
	db, err := sql.Open(driverName, r.DSN)
	if err != nil {
		return nil, errors.New("invalid connection configuration")
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	args := make([]any, len(r.Params))
	for i, p := range r.Params {
		switch v := p.(type) {
		case json.Number:
			if n, e := v.Int64(); e == nil {
				args[i] = n
			} else {
				n, e := v.Float64()
				if e != nil {
					return nil, e
				}
				args[i] = n
			}
		case nil, string, float64, bool:
			args[i] = v
		default:
			return nil, errors.New("unsupported parameter type")
		}
	}
	switch r.Operation {
	case "ping":
		if err = db.PingContext(ctx); err != nil {
			return nil, errors.New("could not connect to data source")
		}
		return map[string]bool{"connected": true}, nil
	case "execute":
		result, err := db.ExecContext(ctx, r.Statement, args...)
		if err != nil {
			return nil, errors.New("statement failed; verify the SQL and permissions before retrying")
		}
		count, err := result.RowsAffected()
		if err != nil {
			return map[string]any{"affected": nil}, nil
		}
		return map[string]any{"affected": count}, nil
	case "query":
		rows, err := db.QueryContext(ctx, r.Statement, args...)
		if err != nil {
			return nil, errors.New("query failed; verify SQL, parameter syntax and permissions")
		}
		defer rows.Close()
		columns, err := rows.Columns()
		if err != nil {
			return nil, err
		}
		result := make([][]any, 0)
		limited := false
		size := 0
		for rows.Next() {
			values := make([]any, len(columns))
			dest := make([]any, len(columns))
			for i := range values {
				dest[i] = &values[i]
			}
			if err = rows.Scan(dest...); err != nil {
				return nil, errors.New("failed reading rows")
			}
			for i, v := range values {
				switch x := v.(type) {
				case []byte:
					values[i] = string(x)
				case int64:
					if x > 9007199254740991 || x < -9007199254740991 {
						values[i] = fmt.Sprint(x)
					}
				}
			}
			data, err := json.Marshal(values)
			if err != nil {
				return nil, err
			}
			size += len(data)
			if len(result) >= 1000 || size > 2<<20 {
				limited = true
				break
			}
			result = append(result, values)
		}
		if rows.Err() != nil {
			return nil, errors.New("read interrupted")
		}
		return map[string]any{"columns": columns, "rows": result, "truncated": limited}, nil
	default:
		return nil, errors.New("unknown operation")
	}
}
func main() {
	var r request
	decoder := json.NewDecoder(io.LimitReader(bufio.NewReader(os.Stdin), 1<<20))
	decoder.UseNumber()
	if err := decoder.Decode(&r); err != nil {
		fmt.Fprintln(os.Stderr, "invalid input")
		os.Exit(1)
	}
	value, err := run(r)
	if err != nil {
		json.NewEncoder(os.Stdout).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(os.Stdout).Encode(map[string]any{"result": value})
}
