package transport

import (
	"atm-engine/internal/service"
	"encoding/json"
	"fmt"
	"net/http"
)

type ATMRequest struct {
	Action string `json:"action"`
	Value  string `json:"value"`
}

func ATMHandler(svc *service.ATMService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var req ATMRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Yanlış sorğu"})
			return
		}

		switch req.Action {
		case "insert":
			msg := svc.InsertCard()
			json.NewEncoder(w).Encode(map[string]string{"message": msg, "step": "pin"})

		case "verify":
			err := svc.VerifyPIN(req.Value)
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"message": "PIN təsdiqləndi. Məbləği daxil edin.", "step": "withdraw"})

		case "withdraw":
			var amount float64
			fmt.Sscanf(req.Value, "%f", &amount)

			newBalance, err := svc.Withdraw(amount)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
			msg := fmt.Sprintf("Pul çıxarıldı. Yeni balans: %.2f AZN", newBalance)
			json.NewEncoder(w).Encode(map[string]string{"message": msg, "step": "done"})
		}
	}
}
