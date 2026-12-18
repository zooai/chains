// Zoo EVM plugin — Zoo C-Chain EVM with all precompiles enabled.
//
// Every precompile is explicitly imported. No umbrella packages.
// Genesis determines which are active at which block/timestamp.
package main

import (
	"context"
	"fmt"
	"os"

	"lux.network/evm/plugin/evm"
	"lux.network/log"
	"lux.network/sys/ulimit"
	"lux.network/version"
	"lux.network/vm/rpc"

	// ── Curves ───────────────────────────────────────────
	_ "lux.network/precompile/bls12381"  // 0x000B-0x0011 BLS12-381 (EIP-2537)
	_ "lux.network/precompile/ed25519"   // 0x3211 Ed25519 verify
	_ "lux.network/precompile/secp256r1" // 0x0100 P-256 verify (EIP-7212)
	_ "lux.network/precompile/sr25519"   // 0x0A00 Substrate SR25519 verify

	// ── VRF ──────────────────────────────────────────────
	_ "lux.network/precompile/vrf" // 0x3213 ECVRF verify (RFC 9381)

	// ── Post-Quantum (FIPS 203/204/205) ──────────────────
	_ "lux.network/precompile/corona" // 0x012206 Corona Ring-LWE threshold verify
	_ "lux.network/precompile/mldsa"  // 0x0200..06 ML-DSA verify (Dilithium)
	_ "lux.network/precompile/mlkem"  // 0x0200..07 ML-KEM encap/decap (Kyber)
	_ "lux.network/precompile/slhdsa" // 0x0600..01 SLH-DSA verify (SPHINCS+)
	_ "lux.network/precompile/xwing"  // 0x2221 X-Wing hybrid KEM (X25519+ML-KEM)

	// ── Hashing / ZK Curves ─────────────────────────────
	_ "lux.network/precompile/babyjubjub" // 0x0500..07 Baby Jubjub (BN254 twisted Edwards)
	_ "lux.network/precompile/blake3"     // 0x0500..04 Blake3 hash
	_ "lux.network/precompile/pasta"      // 0x0500..08 Pallas + Vesta (Halo2)
	_ "lux.network/precompile/pedersen"   // 0x0500..06 Pedersen commitment (BN254)
	_ "lux.network/precompile/poseidon"   // 0x0500..05 Poseidon2 ZK-friendly hash

	// ── Threshold Signatures ─────────────────────────────
	_ "lux.network/precompile/cggmp21" // 0x0800..03 CGGMP21 ECDSA threshold
	_ "lux.network/precompile/frost"   // 0x0800..02 FROST EdDSA threshold

	// ── AI ────────────────────────────────────────────────
	_ "lux.network/precompile/ai"          // 0x0300 AI mining / inference
	_ "lux.network/precompile/attestation" // 0x0300..01 TEE attestation (NVTrust/SGX/SEV-SNP/TDX)
	_ "lux.network/precompile/compute"     // 0x0300..10 AI compute marketplace

	// ── PQ Threshold / STARK (LP-4200, 0x012204-08) ──────
	// Successors to the retired quasar umbrella precompile.
	_ "lux.network/precompile/hqc"      // 0x012208 HQC code-based KEM (family-disjoint backup)
	_ "lux.network/precompile/magnetar" // 0x012207 Magnetar threshold SLH-DSA verify (FIPS 205 byte-equal)
	_ "lux.network/precompile/p3q"      // 0x012205 P3Q strict-PQ STARK verify
	_ "lux.network/precompile/pulsar"   // 0x012204 Pulsar threshold ML-DSA verify (FIPS 204 byte-equal)

	// ── Bridge ───────────────────────────────────────────
	_ "lux.network/precompile/bridge" // 0x0440-0443 Gateway + Router + Verifier + Liquidity

	// ── FHE ──────────────────────────────────────────────
	_ "lux.network/precompile/fhe" // 0x0700 Fully homomorphic encryption

	// ── ZK Proofs ────────────────────────────────────────
	_ "lux.network/precompile/zk" // 0x0900 Groth16 + PLONK + fflonk + Halo2

	// ── Encryption / Privacy ─────────────────────────────
	_ "lux.network/precompile/curve25519" // 0x9204 Edwards25519 point ops
	_ "lux.network/precompile/hpke"       // 0x9200 HPKE seal (public-key encrypt only)
	_ "lux.network/precompile/ring"       // 0x9202 Ring signature verify only
	_ "lux.network/precompile/x25519"     // 0x9203 X25519 Diffie-Hellman

	// ── DEX (LX Suite 0x9010-0x9080) ─────────────────────
	_ "lux.network/precompile/dex"        // Pool + Oracle + Router + Hooks + Flash + Book + Vault + Price + Lend + Repayer + Liquidator + Transmuter
	_ "lux.network/precompile/stableswap" // 0x0400..60 Curve StableSwap AMM invariant

	// ── Graph ────────────────────────────────────────────
	_ "lux.network/precompile/graph" // 0x0500 On-chain GraphQL

	// ── Blob ─────────────────────────────────────────────
	_ "lux.network/precompile/kzg4844" // 0xB002 EIP-4844 KZG commitments

	// ── Registry ─────────────────────────────────────────
	_ "lux.network/precompile/registry" // Precompile registry + BLS12-381 curves
)

func main() {
	versionStr := fmt.Sprintf("Zoo-EVM/1.0.0 [node=%s, rpcchainvm=%d]", version.Current, version.RPCChainVMProtocol)

	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(versionStr)
		os.Exit(0)
	}

	if err := ulimit.Set(ulimit.DefaultFDLimit, log.Root()); err != nil {
		fmt.Fprintf(os.Stderr, "failed to set fd limit: %s\n", err)
		os.Exit(1)
	}

	if err := rpc.Serve(context.Background(), log.Root(), &evm.VM{}); err != nil {
		fmt.Fprintf(os.Stderr, "rpc.Serve error: %s\n", err)
		os.Exit(1)
	}
}
