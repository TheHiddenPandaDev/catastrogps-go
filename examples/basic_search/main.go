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

func main() {
	client, err := catastrogps.New(os.Getenv("CATASTROGPS_API_KEY"))
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	parcel, err := client.GetParcel(ctx, "9872023VH5797S0001WX", "")
	var apiErr *catastrogps.APIError
	switch {
	case errors.Is(err, catastrogps.ErrAmbiguous) && errors.As(err, &apiErr):
		fmt.Println("several countries match:", apiErr.Candidates())
		return
	case errors.Is(err, catastrogps.ErrQuotaExceeded):
		fmt.Println("monthly quota and prepaid balance used up")
		return
	case err != nil:
		log.Fatal(err)
	}
	fmt.Println(parcel.Reference, parcel.Municipality, parcel.Latitude, parcel.Longitude, parcel.ParcelArea)

	match, err := client.ParcelAt(ctx, 52.2297, 21.0122, "")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(match.Country, match.Reference)

	motion, err := client.GroundMotion(ctx, parcel.Reference, catastrogps.LocatedOptions{})
	if err != nil {
		log.Fatal(err)
	}
	if motion.GroundMotion != nil {
		fmt.Printf("%s: %.1f mm/year\n", motion.GroundMotion.Class, motion.GroundMotion.Vertical.MeanMMYear)
	}

	if quota := client.LastQuota(); quota != nil && quota.Remaining != nil {
		fmt.Println("quota left this month:", *quota.Remaining)
		if quota.Overage != nil {
			fmt.Printf("prepaid balance: %.2f EUR\n", quota.Overage.BalanceEUR)
		}
	}
}
