package core

type State struct {
    Balances        map[string]int64
    VaultLocked     map[string]int64
    TreasuryBalance int64
}

func NewState() *State {
    return &State{
        Balances:        make(map[string]int64),
        VaultLocked:     make(map[string]int64),
        TreasuryBalance: 0,
    }
}
