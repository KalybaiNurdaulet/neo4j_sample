package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"text/tabwriter"


	neo "github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

const (
	dbUri      = "bolt://localhost:7687"
	dbUser     = "neo4j"
	dbPassword = "password123" 
)

func main() {
	ctx := context.Background()

	driver, err := neo.NewDriverWithContext(dbUri, neo.BasicAuth(dbUser, dbPassword, ""))
	if err != nil {
		log.Fatalf(" Ошибка драйвера: %v", err)
	}
	defer driver.Close(ctx)

	err = driver.VerifyConnectivity(ctx)
	if err != nil {
		log.Fatalf(" База недоступна. Запусти Docker! %v", err)
	}

	session := driver.NewSession(ctx, neo.SessionConfig{AccessMode: neo.AccessModeWrite})
	defer session.Close(ctx)

	query := `
	MATCH (c:Component)
	OPTIONAL MATCH (others)-[:DEPENDS_ON]->(c)
	WITH c, count(DISTINCT others) AS fanIn
	OPTIONAL MATCH (c)-[:DEPENDS_ON]->(deps)
	WITH c, fanIn, count(DISTINCT deps) AS fanOut
	RETURN 
		c.name AS name, 
		fanIn AS ca, 
		fanOut AS ce, 
		CASE WHEN (fanIn + fanOut) = 0 THEN 0.0 ELSE toFloat(fanOut) / (fanIn + fanOut) END AS instability
	ORDER BY instability ASC
	`

	result, err := session.Run(ctx, query, nil)
	if err != nil {
		log.Fatalf(" Ошибка запроса: %v", err)
	}

	fmt.Println("\n📊 Результаты анализа стабильности:")
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', tabwriter.Debug)
	fmt.Fprintln(w, "| Component\t| Fan-in (Ca)\t| Fan-out (Ce)\t| Instability (I)\t|")
	fmt.Fprintln(w, "| :---\t| :--:\t| :--:\t| :--:\t|")

	for result.Next(ctx) {
		record := result.Record()
		name, _ := record.Get("name")
		ca, _ := record.Get("ca")
		ce, _ := record.Get("ce")
		instability, _ := record.Get("instability")

		fmt.Fprintf(w, "| %v\t| %v\t| %v\t| %.3f\t|\n", 
			name, ca, ce, instability.(float64))
	}
	w.Flush()
}