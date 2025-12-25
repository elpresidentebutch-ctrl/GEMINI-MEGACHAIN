package ai

import (
    "fmt"

    "geminimegachain/internal/bank"
    "geminimegachain/internal/treasury"
    "geminimegachain/internal/vault"
)

type AIAgent struct {
    bank     *bank.BankKeeper
    treasury *treasury.TreasuryKeeper
    vault    *vault.VaultKeeper
}

func NewAIAgent(
    bank *bank.BankKeeper,
    treasury *treasury.TreasuryKeeper,
    vault *vault.VaultKeeper,
) *AIAgent {
    return &AIAgent{
        bank:     bank,
        treasury: treasury,
        vault:    vault,
    }
}

func (ai *AIAgent) ScoreTransaction(from string, to string, amount int64) int {
    fmt.Println("AI: scoring transaction", from, "->", to, "amount", amount)
    return 10
}

func (ai *AIAgent) AnalyzeVault(addr string) string {
    locked := ai.vault.Locked(addr)
    return fmt.Sprintf("AI: %s has %d locked tokens", addr, locked)
}
