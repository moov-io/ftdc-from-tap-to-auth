package issuer_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/moov-io/ftdc-from-tap-to-auth/issuer"
	"github.com/moov-io/ftdc-from-tap-to-auth/issuer/models"
	"github.com/moov-io/ftdc-from-tap-to-auth/log"
	"github.com/stretchr/testify/require"
)

// Just a simple test
func TestAPI(t *testing.T) {
	router := chi.NewRouter()

	api := issuer.NewAPI(log.New(), issuer.NewService(log.New(), issuer.NewRepository(), nil))
	api.AppendRoutes(router)

	t.Run("create account", func(t *testing.T) {
		create := models.CreateAccount{
			OwnerName: "John Doe",
			Balance:   10_00,
			Currency:  "USD",
		}

		jsonReq, _ := json.Marshal(create)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/accounts", bytes.NewBuffer(jsonReq))
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)

		account := models.Account{}
		err := json.Unmarshal(w.Body.Bytes(), &account)
		require.NoError(t, err)

		require.Equal(t, create.Balance, account.AvailableBalance)
		require.Equal(t, create.Currency, account.Currency)
		require.NotEmpty(t, account.ID)
	})
}

func TestAPI_IssueCard(t *testing.T) {
	router := chi.NewRouter()

	api := issuer.NewAPI(log.New(), issuer.NewService(log.New(), issuer.NewRepository(), nil))
	api.AppendRoutes(router)

	createAccount := func(t *testing.T) string {
		t.Helper()

		jsonReq, err := json.Marshal(models.CreateAccount{
			OwnerName: "John Doe",
			Balance:   10_00,
			Currency:  "USD",
		})
		require.NoError(t, err)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/accounts", bytes.NewBuffer(jsonReq))
		router.ServeHTTP(w, req)
		require.Equal(t, http.StatusCreated, w.Code)

		account := models.Account{}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &account))

		return account.ID
	}

	t.Run("unknown account returns not found", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/accounts/unknown-account/cards", http.NoBody)
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("card without body", func(t *testing.T) {
		accountID := createAccount(t)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/accounts/"+accountID+"/cards", http.NoBody)
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)

		card := models.Card{}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &card))
		require.NotEmpty(t, card.Number)
		require.Empty(t, card.ExpirationDate)
		require.Empty(t, card.CardVerificationValue)
	})

	t.Run("card without flash keeps expiry and cvv from body", func(t *testing.T) {
		accountID := createAccount(t)

		body := `{"expiry": "0935", "pin": "2233", "cvv": "1234"}`
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/accounts/"+accountID+"/cards", bytes.NewBufferString(body))
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)

		card := models.Card{}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &card))
		require.Equal(t, "0935", card.ExpirationDate)
		require.Equal(t, "1234", card.CardVerificationValue)
	})

	t.Run("invalid body returns bad request", func(t *testing.T) {
		accountID := createAccount(t)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/accounts/"+accountID+"/cards", bytes.NewBufferString("{"))
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
	})
}
