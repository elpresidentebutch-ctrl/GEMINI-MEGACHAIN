package vault

import (
    "fmt"

    "geminimegachain/internal/core"
    "geminimegachain/internal/bank"
)

type VaultKeeper struct {
    state *core.State
    bank  *bank.BankKeeper
}

func NewVaultKeeper(state *core.State, bank *bank.BankKeeper) *VaultKeeper {
    return &VaultKeeper{
        state: state,
        bank:  bank,
    }
}

func (vk *VaultKeeper) Lock(addr string, amount int64) {
    fmt.Println("Vault: locking", amount, "from", addr)
    vk.bank.SendCoins(addr, "vault", amount)
    vk.state.VaultLocked[addr] += amount
}

func (vk *VaultKeeper) Locked(addr string) int64 {
    return vk.state.VaultLocked[addr]
}
