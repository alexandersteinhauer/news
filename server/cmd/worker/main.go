package main

import (
	"context"
	"log"
	"os"

	"news/db"
	nw "news/worker"

	"github.com/jackc/pgx/v5"
	tc "go.temporal.io/sdk/client"
	tw "go.temporal.io/sdk/worker"
)

func main() {
	client, err := tc.Dial(tc.Options{
		HostPort: os.Getenv("TEMPORAL_URL"),
	})
	if err != nil {
		log.Fatalln("unable to create client", err)
	}
	defer client.Close()

	conn, err := pgx.Connect(context.Background(), os.Getenv("DB_URL"))
	if err != nil {
		log.Fatalln("failed to connect to db", err)
	}
	q := db.New(conn)

	worker := tw.New(client, "default", tw.Options{})
	a := nw.Activities{
		Queries: q,
	}
	worker.RegisterActivity(&a)
	worker.RegisterWorkflow(nw.IngestHNFrontPage)
	worker.RegisterWorkflow(nw.IngestTagesschau)

	err = worker.Run(tw.InterruptCh())
	if err != nil {
		log.Fatalln("unable to start worker", err)
	}
}
