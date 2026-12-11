package tools

import (
	"os/user"
	"time"
)

type mockDB struct{}

var mockLoginDetails = map[string]LoginDetails {
	"alex": {
		Authtoken: "123ABC",
		Username: "alex",
	},	
	"jason": {
		Authtoken: "456DEF",
		Username: "lucia",
	},
	"lucia": {
		Authtoken: "789GHI",
		Username: "lucia",
	},
}

var mockCoinDetails = map[string]CoinDetails {
	"alex": {
		Coins: 100,
		Username: "alex",
	},	
	"jason": {
		Coins: 200,
		Username: "lucia",
	},
	"lucia": {
		Coins: 300,
		Username: "lucia",
	},
}

func(d *mockDB) GetUserLoginDetails(username string) *LoginDetails {
	time.Sleep(time.Second * 1)

	var clientData = LoginDetails{}
	clientData, ok := mockLoginDetails[username]
	if !ok {
		return nil
	}

	return &clientData
}

func (d *mockDB) GetUserCoins(username string) *CoinDetails {
	time.Sleep(time.Second * 1)

	var clientData = CoinDetails{}
	clientData, ok := mockCoinDetails[username]
	if !ok {
		return nil
	}

	return &clientData
}

func (d *mockDB) SetupDatabase() error {
	return nil
}