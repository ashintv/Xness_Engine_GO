package main

type Balance_ struct {
	Usd_balance int
	Asset       map[string]int
}

type User struct {
	id       int
	Username string
	Balance  Balance_
}

type Order struct {
	id    int
	qty   int
	asset string
	User  User
}

type Tradeamanger struct {
	Users       []User
	AssetsPrice map[string]int
	openOrders  []Order
}

func (tr *Tradeamanger) AddUser(u string) int {
	id := len(tr.Users) + 1
	var user User
	user.id = id
	user.Username = u
	user.Balance = Balance_{
		Usd_balance: 1022,
	}
	tr.Users = append(tr.Users, user)
	return id
}

func (tr *Tradeamanger) BuyAsset(asset string, qty int, id int) (orderId int) {
	for i := range tr.Users {
		if id == tr.Users[i].id {
			if tr.Users[i].Balance.Usd_balance >= tr.AssetsPrice[asset] {
				tr.Users[i].Balance.Usd_balance -= (qty * tr.AssetsPrice[asset])
				tr.Users[i].Balance.Asset[asset] = qty
				orderId = len(tr.openOrders) + 1
				open := Order{
					id:    orderId,
					asset: asset,
					qty:   qty,
				}
				tr.openOrders = append(tr.openOrders, open)
				return
			}
		}
	}
	orderId = -1
	return
}

func (tr *Tradeamanger) SellAsset(id int) (bool, int) {
	for i := range tr.openOrders {
		if tr.openOrders[i].id == id {
			userId := tr.openOrders[i].User.id
			asset := tr.openOrders[i].asset
			pnl := tr.AssetsPrice[asset] * tr.openOrders[i].qty

			for j := range tr.Users {
				if tr.Users[j].id == userId {
					tr.Users[j].Balance.Usd_balance += pnl
					tr.Users[j].Balance.Asset[asset] -= tr.openOrders[i].qty
					return true, pnl
				}
			}

		}
	}
	return false , -1
}
