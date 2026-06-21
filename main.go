package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := flag.Int("port", 5938, "server port")
	flag.Parse()

	if err := InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/api/campers", handleCampers)
	mux.HandleFunc("/api/campers/", handleCamper)
	mux.HandleFunc("/api/camper-stats", handleCamperStats)
	mux.HandleFunc("/api/plans", handleTrainingPlans)
	mux.HandleFunc("/api/plans/", handleTrainingPlan)
	mux.HandleFunc("/api/plan-stats", handlePlanStats)
	mux.HandleFunc("/api/records", handleCompletionRecords)
	mux.HandleFunc("/api/type-stats", handleTypeStats)

	mux.HandleFunc("/", handleStatic)
	mux.HandleFunc("/index.html", handleStatic)
	mux.HandleFunc("/app.js", handleStatic)
	mux.HandleFunc("/style.css", handleStatic)

	addr := fmt.Sprintf("localhost:%d", *port)
	log.Printf("Server starting on %s", addr)
	log.Printf("Open http://%s in your browser", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
