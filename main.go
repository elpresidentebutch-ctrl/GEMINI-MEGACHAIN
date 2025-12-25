package main

import (
    "fmt"

    "geminimegachain/internal/core"
    "geminimegachain/internal/bank"
    "geminimegachain/internal/vault"
    "geminimegachain/internal/treasury"
    "geminimegachain/internal/ai"
)

func main() {
    state := core.NewState()

    bankKeeper := bank.NewBankKeeper(state)
    vaultKeeper := vault.NewVaultKeeper(state, bankKeeper)
    treasuryKeeper := treasury.NewTreasuryKeeper(state, bankKeeper)

    aiAgent := ai.NewAIAgent(bankKeeper, treasuryKeeper, vaultKeeper)

    state.Balances["alice"] = 1_000_000
    state.Balances["bob"] = 500_000

    bankKeeper.SendCoins("alice", "bob", 50_000)
    vaultKeeper.Lock("alice", 100_000)
    treasuryKeeper.Deposit("bob", 25_000)

    score := aiAgent.ScoreTransaction("alice", "bob", 50_000)
    fmt.Println("AI transaction score:", score)

    summary := aiAgent.AnalyzeVault("alice")
    fmt.Println(summary)

    fmt.Println("Final Balances:")
    fmt.Println("Alice:", bankKeeper.GetBalance("alice"))
    fmt.Println("Bob:", bankKeeper.GetBalance("bob"))
    fmt.Println("Treasury:", treasuryKeeper.Balance())
}
