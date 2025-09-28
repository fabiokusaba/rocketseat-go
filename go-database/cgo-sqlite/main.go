package main

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func main() {
	db, err := sql.Open("sqlite3", "./foo.db")
	if err != nil {
		panic(err)
	}

	createTableSql := `CREATE TABLE foo(id INTEGER NOT NULL PRIMARY KEY,name TEXT);`

	res, err := db.Exec(createTableSql)
	if err != nil {
		panic(err)
	}
	fmt.Println(res.RowsAffected())

	insertSql := `INSERT INTO foo(id, name) VALUES (1, "fabio");`

	res, err = db.Exec(insertSql)
	if err != nil {
		panic(err)
	}
	fmt.Println(res.RowsAffected())

	querySql := `SELECT * FROM foo WHERE id = ?;`

	var user User
	if err := db.QueryRow(querySql, 1).Scan(&user.ID, &user.Name); err != nil {
		panic(err)
	}
	fmt.Println(user)

	deleteSql := `DELETE FROM foo WHERE id = ?;`
	if _, err := db.Exec(deleteSql, 1); err != nil {
		panic(err)
	}
}
