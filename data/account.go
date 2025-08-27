package data

type Account struct {
	Account_id     string  `json:"account_id"`
	Account_number string  `json:"account_number"`
	Owner_id       string  `json:"owner_id"`
	Open_date      string  `json:"open_date"`
	Close_date     string  `json:"close_date"`
	Balance        float64 `json:"balance"`
}

/*
Account_id
Account_number
Owner_id
Open_date
Close_date
Balance
*/
