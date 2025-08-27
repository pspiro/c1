package handlers

import (
	"abc/data"
	"abc/database"
	"abc/lib"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
)

type Err struct {
	Text string
}

type Empty struct{}

// createAccount adds a new account to the db
func CreateAccount(w http.ResponseWriter, r *http.Request, param string) {
	reqPost(r)

	acc := readJsonToAcct(r)
	acctNum := newAcctNum(10)

	require(len(acc.Owner_id) > 0, "owner_id is invalid")
	require(len(acc.Open_date) > 0, "open_date is invalid") // validate valid date. pas
	require(acc.Balance >= 0, "balance is invalid")

	// Insert statement with parameterized query to prevent SQL injection
	var account_id string
	query := `INSERT INTO accounts (account_number, owner_id, open_date, balance) VALUES ($1, $2, $3, $4) RETURNING account_id`
	err := database.Db.QueryRow(query, acctNum, acc.Owner_id, acc.Open_date, acc.Balance).
		Scan(&account_id)
	require(err == nil, fmt.Sprintf("Database error: %v", err))

	fmt.Printf("Inserted account with ID: %v\n", account_id)

	resp := data.Account{
		Account_id:     account_id,
		Account_number: acctNum,
		Owner_id:       acc.Owner_id,
		Open_date:      acc.Open_date,
		Close_date:     "", // maybe add this conditionally
		Balance:        acc.Balance,
	}

	writeJson(w, 202, resp)
}

// readAccount handler

func ReadAccount(w http.ResponseWriter, r *http.Request, account_id string) {
	reqGet(r)
	require(account_id != "", "Missing account_id in query")

	acct := fetchAccount(toInt(account_id))
	require(acct != nil, "Account not found")

	writeJson(w, 200, acct)
}

type Scannable interface {
	Scan(dest ...any) error
}

func fetchAccount(account_id int) *data.Account {
	var closeDate *string

	var acct data.Account
	err := database.Db.QueryRow("SELECT * FROM accounts WHERE account_id = $1", account_id).Scan(
		&acct.Account_id,
		&acct.Account_number,
		&acct.Owner_id,
		&acct.Open_date,
		&closeDate, // could be nil
		&acct.Balance,
	)

	// return nil if no account found
	if err == sql.ErrNoRows {
		return nil
	}

	if closeDate != nil {
		acct.Close_date = *closeDate
	}

	require(err == nil, fmt.Sprintf("Database error: %v", err))

	return &acct
}

func fetchAccounts(account_id string) []data.Account {
	// query for all matching rows
	rows, err := database.Db.Query("SELECT * from accounts")
	require(err == nil || err == sql.ErrNoRows, fmt.Sprintf("Database error: %v", err))

	defer rows.Close()

	// add all rows to an array
	accounts := []data.Account{}
	for rows.Next() {
		var acct data.Account
		scanRow(rows, &acct)

		lib.Add(&accounts, acct)
	}

	return accounts
}

func scanRow(row Scannable, acct *data.Account) {
	err := row.Scan(
		&acct.Account_id,
		&acct.Account_number,
		&acct.Owner_id,
		&acct.Open_date,
		&acct.Close_date,
		&acct.Balance,
	)

	require(err == nil, fmt.Sprintf("Database error: %v", err))
}

// updateAccount handler

func UpdateAccount(w http.ResponseWriter, r *http.Request, param string) {
}

// deleteAccount handler

func DeleteAccount(w http.ResponseWriter, r *http.Request, account_id string) {
	reqGet(r)
	require(account_id != "", "Missing account_id in query")
	id := toInt(account_id)

	result, err := database.Db.Exec("delete from accounts where account_id = $1", id)
	require(err == nil, "Database error when deleting")

	rows, _ := result.RowsAffected()
	require(rows >= 1, "The specified account could not be found")

	writeJson(w, 200, Empty{})
}

// searchAccount handler

func SearchAccount(w http.ResponseWriter, r *http.Request, param string) {
}

func EndpointNotFound(w http.ResponseWriter, r *http.Request, param string) {
	writeJson(w, 400, Err{"Invalid endpoint"})
}

func require(v bool, text string) {
	if !v {
		panic(text)
	}
}

func readJsonToAcct(r *http.Request) data.Account {
	var acc data.Account
	lib.Parse(r, &acc)
	return acc
}

func toInt(text string) int {
	val, err := strconv.Atoi(text)
	if err != nil {
		panic("Invalid account id - " + err.Error())
	}
	return val
}

func reqPost(r *http.Request) {
	require(r.Method == http.MethodPost, "Method not allowed (expected POST)")
}

func reqGet(r *http.Request) {
	require(r.Method == http.MethodGet, "Method not allowed (expected GET)")
}

// newAcc returns an n-digit random account number consisting of numbers and capital letters
func newAcctNum(theLength int) string {
	// create byte array
	var letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

	// allocate array to hold result
	var ret = make([]byte, theLength)

	// fill the array with random letters
	for i := 0; i < theLength; i++ {
		rnd := lib.NextInt(len(letters))
		ret[i] = letters[rnd]
	}

	// return it as a string
	return string(ret)
}

func writeJson(w http.ResponseWriter, code int, obj any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(obj)
}

func HandleError(w http.ResponseWriter, ex any) {
	text := lib.Str(ex)
	log.Println("--Error--: " + text)
	writeJson(w, 400, Err{text})
}
