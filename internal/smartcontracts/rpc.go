package smartcontracts

// EVMConnection provides the RPC links to Solana, HBAR, Ethereum testnets/mainnets.
type EVMConnection struct {
	RPCUrl string
}

func PollForOnChainEvents() {
	// Watch the blockchain. If a DAO vote passes, tell S&box to open the map sector.
}
