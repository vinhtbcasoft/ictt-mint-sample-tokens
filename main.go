package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

const tokenABI = `[
    {
        "type": "function",
        "name": "mint",
        "stateMutability": "nonpayable",
        "inputs": [
            {"name": "to", "type": "address"},
            {"name": "amount", "type": "uint256"}
        ],
        "outputs": []
    }
]`

func main() {
	ctx := context.Background()

	rpcURL := os.Getenv("FUJI_RPC_URL")
	privateKey := os.Getenv("FUJI_PRIVATE_KEY")

	tokenAddress := common.HexToAddress(
		"YOUR_TEST_TOKEN_CONTRACT_ADDRESS",
	)

	recipient := common.HexToAddress(
		"YOUR_RECIPIENT_WALLET_ADDRESS",
	)

	// Mint 1,000 tokens with 18 decimals.
	amount := new(big.Int).Mul(
		big.NewInt(1000),
		new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil),
	)

	if err := MintTokens(
		ctx,
		rpcURL,
		privateKey,
		tokenAddress,
		recipient,
		amount,
	); err != nil {
		log.Fatal(err)
	}
}

func MintTokens(
	ctx context.Context,
	rpcURL string,
	privateKeyHex string,
	tokenAddress common.Address,
	recipient common.Address,
	amount *big.Int,
) error {

	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return err
	}
	defer client.Close()

	privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return err
	}

	chainID, err := client.ChainID(ctx)
	if err != nil {
		return err
	}

	auth, err := bind.NewKeyedTransactorWithChainID(
		privateKey, chainID,
	)
	if err != nil {
		return err
	}

	parsedABI, err := abi.JSON(strings.NewReader(tokenABI))
	if err != nil {
		return err
	}

	contract := bind.NewBoundContract(
		tokenAddress, parsedABI, client, client, client,
	)

	tx, err := contract.Transact(auth, "mint", recipient, amount)
	if err != nil {
		return fmt.Errorf("mint transaction failed: %w", err)
	}

	receipt, err := bind.WaitMined(ctx, client, tx)
	if err != nil {
		return err
	}

	if receipt.Status != 1 {
		return fmt.Errorf("mint transaction reverted: %s", tx.Hash())
	}

	fmt.Println("Mint transaction:", tx.Hash().Hex())
	fmt.Println("Recipient:", recipient.Hex())

	return nil
}
