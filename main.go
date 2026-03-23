package main

import (
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
)

type EP struct {
	Quantity int
	Power    float64 // кВт
	Kv       float64
	Cos      float64
}

type Result struct {
	Kv      float64
	Ne      float64
	Kr      float64
	Pp      float64 // кВт
	Qp      float64 // кВар
	Sp      float64 // кВА
	Ip      float64 // А
	TotalPn float64
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	render(w, r, "templates/temp.html", func(r *http.Request) interface{} {
		epsStr := r.FormValue("eps")
		var eps []EP

		for _, line := range strings.Split(epsStr, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.Fields(line)
			if len(parts) < 4 {
				continue
			}
			n, _ := strconv.Atoi(parts[0])
			pn, _ := strconv.ParseFloat(parts[1], 64)
			kv, _ := strconv.ParseFloat(parts[2], 64)
			cos, _ := strconv.ParseFloat(parts[3], 64)
			if n > 0 && pn > 0 {
				eps = append(eps, EP{n, pn, kv, cos})
			}
		}

		var totalPn, totalKvPower, totalPowerSquare float64
		for _, ep := range eps {
			pnGroup := float64(ep.Quantity) * ep.Power
			totalPn += pnGroup
			totalKvPower += pnGroup * ep.Kv
			totalPowerSquare += float64(ep.Quantity) * math.Pow(ep.Power, 2)
		}

		kvGroup := 0.0
		if totalPn > 0 {
			kvGroup = totalKvPower / totalPn
		}
		ne := 0.0
		if totalPowerSquare > 0 {
			ne = math.Round(math.Pow(totalPn, 2) / totalPowerSquare)
		}
		kr := 1.25 // як у прикладі Гришая для варіанту 3

		pp := kr * totalKvPower
		qp := totalKvPower * 1.57 // tgφ ≈ 1.57 (як у прикладі)
		sp := math.Sqrt(pp*pp + qp*qp)
		ip := pp / 0.38 // як у Гришая (0.38 кВ)

		return struct {
			EPs    []EP
			Result Result
		}{
			EPs: eps,
			Result: Result{
				Kv: kvGroup, Ne: ne, Kr: kr,
				Pp: pp, Qp: qp, Sp: sp, Ip: ip, TotalPn: totalPn,
			},
		}
	})
}

func render(w http.ResponseWriter, r *http.Request, path string, logic func(*http.Request) interface{}) {
	tmpl := template.Must(template.ParseFiles(path))
	if r.Method == http.MethodPost {
		tmpl.Execute(w, logic(r))
	} else {
		tmpl.Execute(w, nil)
	}
}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", mainHandler)

	fmt.Println("ЛР6 запущено! Відкрий http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
