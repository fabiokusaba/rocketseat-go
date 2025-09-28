package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type Foo struct {
	Id  int64
	Bar string
}

func main() {
	db, err := sql.Open("mysql", "root:password@/tests")
	if err != nil {
		panic(err)
	}

	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)

	if err := db.Ping(); err != nil {
		panic(err)
	}

	query := "create table foo(id bigint auto_increment primary key, bar varchar(255));"
	if _, err := db.Exec(query); err != nil {
		panic(err)
	}

	query = "insert into foo(bar) values(?);"
	if _, err := db.Exec(query, "foobar"); err != nil {
		panic(err)
	}

	query = "select * from foo limit 1;"
	var foo Foo
	if err := db.QueryRow(query).Scan(&foo.Id, &foo.Bar); err != nil {
		panic(err)
	}

	fmt.Printf("%#+v\n", foo)
}
