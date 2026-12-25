package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	catastrogps "github.com/TheHiddenPandaDev/catastrogps-go/v2"
)

func main() {
	client, err := catastrogps.New(os.Getenv("CATASTROGPS_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	candidates, err := client.SearchAddressCandidates(ctx, catastrogps.AddressQuery{
		Q: "Avenida José Rodríguez de la Borbolla Camoyán 10, Dos Hermanas",
	})
	if err != nil {
		log.Fatal(err)
	}
	if len(candidates.Candidates) == 0 {
		log.Fatal("no candidates")
	}
	finca := candidates.Candidates[0]
	fmt.Println(finca.Reference, finca.Country, finca.Confidence)

	country := finca.Country
	if country != "PV" && country != "NA" {
		country = ""
	}
	units, err := client.Units(ctx, finca.Reference, catastrogps.UnitsOptions{Country: country})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("units:", units.PropertyUnitCount, "source:", units.DataSource, units.DataDate)
	for _, u := range units.Units {
		fmt.Println(u.Reference, u.Use, u.Area, u.OwnershipShare, u.Staircase, u.Floor, u.Door)
	}
	fmt.Println(units.Attribution)

	refreshed, err := client.Units(ctx, finca.Reference, catastrogps.UnitsOptions{Country: country, Previous: units})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("changed since last import:", refreshed.Changed)
}
