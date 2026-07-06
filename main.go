package main

import (
	"fmt"
	"net/http"
	"strconv"
	"html/template"
)

type Investor struct {
	ID               int     
	Name             string  
	InvestmentAmount float64 
	ROIPercentage    float64 
	MonthlyReturn    float64 
}

// Updated structure to pass metrics into the executive cards
type DashboardData struct {
	CompanyName        string
	Investors          []Investor
	TotalInvestors     int
	TotalCapital       float64
	TotalMonthlyPayout float64
}

var InvestorLedger []Investor
var nextID = 1

func main() {
	tmpl := template.Must(template.ParseFiles("index.html"))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			name := r.FormValue("name")
			amountStr := r.FormValue("amount")
			roiStr := r.FormValue("roi") 
			
			amount, _ := strconv.ParseFloat(amountStr, 64)
			roi, _ := strconv.ParseFloat(roiStr, 64)
			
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

		// Calculate total dashboard metrics dynamically
		var totalCapital float64
		var totalPayout float64
		for _, inv := range InvestorLedger {
			totalCapital += inv.InvestmentAmount
			totalPayout += inv.MonthlyReturn
		}

		data := DashboardData{
			CompanyName:        "Rubies Farm and Integrated Ventures",
			Investors:          InvestorLedger,
			TotalInvestors:     len(InvestorLedger),
			TotalCapital:       totalCapital,
			TotalMonthlyPayout: totalPayout,
		}

		tmpl.Execute(w, data)
	})

	fmt.Println("Rubies Farm advanced dashboard system running...")
	http.ListenAndServe(":8080", nil)
}

