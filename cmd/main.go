package main

import (
	"atm-engine/internal/service"
	"atm-engine/internal/transport"
	"fmt"
	"net/http"
)

func main() {
	atmSvc := service.NewATMService()

	fs := http.FileServer(http.Dir("./web"))
	http.Handle("/", fs)

	http.HandleFunc("/api/atm", transport.ATMHandler(atmSvc))

	fmt.Println("🚀 ATM Sistemi 8080 portunda işə düşdü...")
	fmt.Println("👉 Keçid edin: http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("Server xətası: %s\n", err)
	}
}
