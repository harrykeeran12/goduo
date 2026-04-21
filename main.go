package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"
)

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

// Output JSON file.
type StreakJSON struct {
	StreakNumber int  `json:"streakNumber"`
	Today        bool `json:"today"`
}

func getStreakStats(w http.ResponseWriter, r *http.Request) {
	textHandler := slog.NewTextHandler(os.Stderr, nil)
	myslog := slog.New(textHandler)

	myslog.Info("Getting streak stats...")

	username, found := os.LookupEnv("DUOLINGO_USERNAME")

	if !found {
		myslog.Error("Need Duolingo username as an env variable.")
		panic("Duolingo username not present.")
	}

	var url string = "http://www.duolingo.com/2017-06-30/users?username=" + username + "&fields=streak,streakData%7BcurrentStreak,previousStreak%7D%7D"
	resp, err := http.Get(url)

	if err != nil {
		myslog.Error(err.Error())
		panic("Error with getting Duolingo information.")

	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		myslog.Error(err.Error())
		panic("Error with getting Duolingo response.")
	}
	defer resp.Body.Close()

	var data Users

	err = json.Unmarshal([]byte(body), &data)

	// var streak = data["users"]

	streakNumber := data.DuolingoUsers[0].StreakData.CurrentStreak.Length

	lastUpdated, err := time.Parse("2006-01-02", data.DuolingoUsers[0].StreakData.CurrentStreak.EndDate)
	if err != nil {
		myslog.Error(err.Error())
		panic("Could not parse Duolingo data.")
	}

	todayDate := time.Now()

	// fmt.Printf("Today's date is %v\n", todayDate)

	// fmt.Printf("Streak was last updated on %v\n", lastUpdated)

	a, b, c := todayDate.Date()
	d, e, f := lastUpdated.Date()

	var jsonObj StreakJSON

	jsonObj.StreakNumber = streakNumber

	if a == d && b == e && c == f {
		// fmt.Printf("Your Duolingo streak has lasted for %v days! \n", streakNumber)
		jsonObj.Today = true
	} else {
		// fmt.Printf("Time to do your Duolingo today!\n")
		jsonObj.Today = false
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	myslog.Info(fmt.Sprintf("Writing JSON object with streak number set to %d and today set to %t", jsonObj.StreakNumber, jsonObj.Today))

	json.NewEncoder(w).Encode(jsonObj)

}

func main() {
	httpPort := os.Getenv("PORT")
	if httpPort == "" {
		httpPort = "3333"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", getStreakStats)
	err := http.ListenAndServe(":"+httpPort, mux)
	if err != nil {
		log.Fatal("Issue with HTTP server. ")
	}

}
