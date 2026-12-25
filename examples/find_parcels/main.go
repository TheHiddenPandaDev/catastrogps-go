package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	catastrogps "github.com/TheHiddenPandaDev/catastrogps-go/v2"
)

const stormDay = "2025-07-03"

func main() {
	client, err := catastrogps.New(os.Getenv("CATASTROGPS_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	err = printOldBlocks(ctx, client)
	if errors.Is(err, catastrogps.ErrPlanRequired) {
		fmt.Println(err)
		return
	}
	if err != nil {
		log.Fatal(err)
	}

	potsdam := catastrogps.Point{Country: "DE", Lat: 52.39451, Lng: 13.03909}
	storm, err := client.SearchWeather(ctx, potsdam, catastrogps.Day(stormDay))
	if err != nil {
		log.Fatal(err)
	}
	if gust := storm.Summary.Measured.MaxGustKmh; gust != nil {
		fmt.Printf("strongest gust: %.1f km/h. %s\n", gust.Value, storm.Attribution)
	}
}

func printOldBlocks(ctx context.Context, client *catastrogps.Client) error {
	oldBlocks := catastrogps.ParcelFilters{
		Municipality: "Zaragoza", MainUses: []string{"residential"},
		YearBuilt: catastrogps.AtMost(1979), Dwellings: catastrogps.AtLeast(20),
	}
	count, err := client.CountParcels(ctx, oldBlocks)
	if err != nil {
		return err
	}
	fmt.Println(count.Parcels, "parcels;", count.UnitsForAll, "units to read them all")

	search := catastrogps.ParcelSearch{ParcelFilters: oldBlocks, Sort: "dwellings", Limit: 3}
	page, err := client.SearchParcels(ctx, search)
	if err != nil {
		return err
	}
	for _, parcel := range page.Items {
		energy, err := client.ParcelEnergy(ctx, parcel.Reference, "ES")
		if err != nil {
			return err
		}
		rating := "without certificates"
		if ratings := energy.Summary.EnergyRating; ratings != nil {
			rating = ratings.MostFrequent
		}
		fmt.Println(parcel.Reference, parcel.Address, parcel.Dwellings, "dwellings", rating)
	}
	fmt.Println(page.Attribution)
	return nil
}
