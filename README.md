# Smod Mainframe: Decentralized Spatial Node Architecture

**Smod Mainframe** is the "Fat-Backend" Golang intelligence layer for a decentralized, spatial 3D simulation. It acts as the bridging protocol between the visual rendering engine (Source 2 / S&box) and external Web3, Agentic AI, and cryptoeconomic endpoints.

## Architecture

This project strictly decouples visual game-state rendering from mathematical asset accounting. 
- **The Thin Client (S&box C#)**: Dedicated solely to spatial XYZ coordinate telemetry, UI, and physics rendering.
- **The Fat Mainframe (Golang)**: Evaluates telemetry through strict M&A due diligence protocols, Triple-Entry Accounting, Zero-Knowledge cryptography, and off-chain Google Agentic AI LLMs.

### Core Modules
- `/internal/accounting`: Connects to Dockerized PostgreSQL. Enforces Triple-Entry ledger standards mimicking the Ian Grigg model.
- `/internal/adapters`: Hosts Chainlink External Adapters for EVM/Solana oracle data bridging.
- `/internal/agentic`: Integrates Google Cloud Vertex AI SDK for autonomous DeFAI workflows and NPC risk assessment.
- `/internal/privacy`: Employs Zero Knowledge proofs and Cypherpunk relay masking.

## Development Collaboration
This architecture purposefully embraces a distributed workflow. 
1. **Frontend / Spatial Engineers (C#)**: Will operate within the discrete S&box directory, focusing linearly on C# networking events, HTML/CSS UI components, and unity-style physics components. 
2. **Backend / Protocol Engineers (Golang)**: Will operate exclusively on this repository, extending API endpoints, RPC hooks, and WSS routers without requiring the game-engine SDK. 

*Designed for high-scale RWA (Real World Asset) and DePIN simulations.*
