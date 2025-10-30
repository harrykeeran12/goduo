package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	// fmt.Printf("Hello World!")
	// const username string = "harrykeeran12"

	username, found := os.LookupEnv("DUOLINGO_USERNAME")

	if !found {
		log.Fatal("Need Duolingo username as an env variable.")
	}
	
	var url string = "http://www.duolingo.com/2017-06-30/users?username=" + username + "&fields=streak,streakData%7BcurrentStreak,previousStreak%7D%7D"
	resp, err := http.Get(url)
	// Types to parse the JSON.
	type CurrentStreak struct {
		StartDate string `json:"startDate"`
		Length    int    `json:"length"`
		EndDate   string `json:"endDate"`
	}
	type StreakData struct {
		CurrentStreak CurrentStreak `json:"currentStreak"`
	}
	type DuolingoUsers struct {
		StreakData StreakData `json:"streakData"`
	}
	type Users struct {
		DuolingoUsers []DuolingoUsers `json:"users"`
	}

	if err != nil {
		log.Fatal(err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	// fmt.Printf("%v\n", string(body))

	var data Users

	err = json.Unmarshal([]byte(body), &data)

	// var streak = data["users"]

	streakNumber := data.DuolingoUsers[0].StreakData.CurrentStreak.Length

	lastUpdated, err := time.Parse("2006-01-02", data.DuolingoUsers[0].StreakData.CurrentStreak.EndDate)
	if err != nil {
		log.Fatal(err)
	}


	todayDate := time.Now()

	// fmt.Printf("Today's date is %v\n", todayDate)

	// fmt.Printf("Streak was last updated on %v\n", lastUpdated)

	a,b,c := todayDate.Date()
	d,e,f := lastUpdated.Date()

	// fmt.Println(a == d)
	// fmt.Println(b == e)
	// fmt.Println(c == f)

	if a == d && b == e && c == f{
		fmt.Printf("Your Duolingo streak has lasted for %v days! \n", streakNumber)
	} else{
		fmt.Printf("Time to do your Duolingo today!\n")
	}


}
