package bank

import (
    "fmt"

    "geminimegachain/internal/core"
)

type BankKeeper struct {
    state *core.State
}

func NewBankKeeper(state *core.State) *BankKeeper {
    return &BankKeeper{state: state}
}

func (bk *BankKeeper) GetBalance(addr string) int64 {
    return bk.state.Balances[addr]
}

func (bk *BankKeeper) SendCoins(from string, to string, amount int64) {
    fmt.Println("Bank: sending", amount, "from", from, "to", to)
    bk.state.Balances[from] -= amount
    bk.state.Balances[to] += amount
}
