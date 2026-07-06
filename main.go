package main

import (
	"fmt"
	"net/http"
	"strconv"
	"html/template"
)

// 1. The box that holds an individual investor's details
type Investor struct {
	ID               int     
	Name             string  
	InvestmentAmount float64 
	ROIPercentage    float64 // Added: Stores the specific percentage for this investment
	MonthlyReturn    float64 
}

// 2. The data structure passed to the visual page
type DashboardData struct {
	CompanyName string
	Investors   []Investor
}

var InvestorLedger []Investor
var nextID = 1

func main() {
	tmpl := template.Must(template.ParseFiles("index.html"))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			name := r.FormValue("name")
			amountStr := r.FormValue("amount")
			roiStr := r.FormValue("roi") // Added: Reads the percentage from the form
			
			amount, _ := strconv.ParseFloat(amountStr, 64)
			roi, _ := strconv.ParseFloat(roiStr, 64)
			
			// Dynamic math: (Amount * ROI Percentage) / 100
			payout := (amount * roi) / 100

			newInvestor := Investor{
				ID:               nextID,
				Name:             name,
				InvestmentAmount: amount,
				ROIPercentage:    roi,
				MonthlyReturn:    payout,
			}
			nextID++

			InvestorLedger = append(InvestorLedger, newInvestor)
		}

		// Bundle the company name and ledger data together for the template
		data := DashboardData{
			CompanyName: "Rubies Farm and Integrated Ventures",
			Investors:   InvestorLedger,
		}

		tmpl.Execute(w, data)
	})

	fmt.Println("Rubies Farm system is running...")
	http.ListenAndServe(":8080", nil)
}

