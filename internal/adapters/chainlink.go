package adapters

// ChainlinkNode acts as the oracle sending spatial S&box data to external blockchains.
// e.g. "Drone reached coordinate X -> trigger escrow release"
type ChainlinkNode struct {
	Endpoint string
}

func PushSpatialDataToChain() {
	// Call smart contract via Chainlink
}
