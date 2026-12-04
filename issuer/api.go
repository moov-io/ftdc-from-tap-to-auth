package issuer

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/moov-io/ftdc-from-tap-to-auth/issuer/models"
)

// API is a HTTP API for the issuer service
type API struct {
	logger *slog.Logger
	issuer *Service
}

func NewAPI(logger *slog.Logger, issuer *Service) *API {
	return &API{
		logger: logger,
		issuer: issuer,
	}
}

func (a *API) AppendRoutes(r chi.Router) {
	r.Route("/accounts", func(r chi.Router) {
		r.Get("/", a.getAccounts)
		r.Post("/", a.createAccount)
		r.Route("/{accountID}", func(r chi.Router) {
			r.Get("/", a.getAccount)
			r.Post("/cards", a.issueCard)
			r.Get("/transactions", a.getTransactions)
		})
	})
}

func (a *API) createAccount(w http.ResponseWriter, r *http.Request) {
	create := models.CreateAccount{}
	err := json.NewDecoder(r.Body).Decode(&create)
	if err != nil {
		a.logger.Error("failed to decode create account request", slog.Any("error", err))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	account, err := a.issuer.CreateAccount(create)
	if err != nil {
		a.logger.Error("failed to create account", slog.Any("error", err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(account)
}

func (a *API) getAccount(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "accountID")

	account, err := a.issuer.GetAccount(accountID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(account)
}

func (a *API) issueCard(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "accountID")

	var shouldFlash bool
	var err error

	flashCard := r.URL.Query().Get("flashCard")
	if flashCard != "" {
		shouldFlash, err = strconv.ParseBool(flashCard)
		if err != nil {
			a.logger.Error("invalid flashCard parameter", slog.Any("error", err))
			http.Error(w, "Invalid flashCard parameter", http.StatusBadRequest)
			return
		}
	}

	// The body is optional. When it is present, the card keeps the expiry and
	// CVV from the body. The flash card feature also needs a valid body.
	cardRequest := models.CardRequest{}
	err = json.NewDecoder(r.Body).Decode(&cardRequest)
	if err != nil && !errors.Is(err, io.EOF) {
		a.logger.Error("failed to decode card request", slog.Any("error", err))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if shouldFlash {
		if err := cardRequest.Validate(); err != nil {
			a.logger.Error("invalid card request", slog.Any("error", err))
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	card, err := a.issuer.IssueCard(accountID, cardRequest, shouldFlash)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		a.logger.Error("failed to issue card", slog.Any("error", err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(card)
}

func (a *API) getTransactions(w http.ResponseWriter, r *http.Request) {
	accountID := chi.URLParam(r, "accountID")

	transactions, err := a.issuer.ListTransactions(accountID)
	if err != nil {
		a.logger.Error("failed to list transactions", slog.Any("error", err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(transactions)
}

func (a *API) getAccounts(w http.ResponseWriter, _ *http.Request) {
	account, err := a.issuer.GetAccounts()
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			a.logger.Error("failed to get accounts", slog.Any("error", err))
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(account)
}
