package treasury

import (
    "fmt"

    "geminimegachain/internal/core"
    "geminimegachain/internal/bank"
)

type TreasuryKeeper struct {
    state *core.State
    bank  *bank.BankKeeper
}

func NewTreasuryKeeper(state *core.State, bank *bank.BankKeeper) *TreasuryKeeper {
    return &TreasuryKeeper{
        state: state,
        bank:  bank,
    }
}

func (tk *TreasuryKeeper) Deposit(addr string, amount int64) {
    fmt.Println("Treasury: deposit", amount, "from", addr)
    tk.bank.SendCoins(addr, "treasury", amount)
    tk.state.TreasuryBalance += amount
}

func (tk *TreasuryKeeper) Balance() int64 {
    return tk.state.TreasuryBalance
}
