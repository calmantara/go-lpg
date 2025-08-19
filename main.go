package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const (
	JSON_FILE_PATH        = "nik.json"         // path to the JSON file containing NIKs
	IDEMPOTENCY_FILE_PATH = "idempotency.json" // path to the JSON file containing idempotency hashes

	LPG_UUID       = "52bd5bed-d9f9-47b2-9a51-baad3bf08899"
	CHANNEL_INJECT = "tnp2k"

	DEFAULT_CATEGORY       = "Rumah Tangga"
	DEFAULT_SOURCE_TYPE_ID = 1

	DAILY_QUOTA_LIMIT     = 3 // daily quota limit
	QUOTA_PER_TRANSACTION = 1 // quota per transaction
)

func main() {
	token := os.Getenv("TOKEN")
	if token == "" {
		fmt.Println("TOKEN environment variable is not set.")

		return
	}

	// read nik from json file or input
	data, err := readJSONFile(JSON_FILE_PATH)
	if err != nil {
		fmt.Println("Error reading JSON file:", err)

		return
	}

	// read idempotency hash from json
	idempotency, err := readJSONFile(IDEMPOTENCY_FILE_PATH)
	if err != nil {
		fmt.Println("Error reading idempotency file:", err)

		return
	}

	hash := idempotencyHash(idempotency)
	defer setIdempotency(&idempotency)

	// fetch stock available
	quota, err := getAvailableStock(token)
	if err != nil {
		fmt.Println("Error fetching available stock:", err)

		return
	}

	for _, nik := range data {
		time.Sleep(7 * time.Second)

		if quota <= 0 {
			fmt.Println("Daily quota limit reached.")

			break
		}

		// set idempotency
		if hash[nik] {
			continue // skip if already processed
		}
		idempotency = append(idempotency, nik)
		hash[nik] = true
		time.Sleep(3 * time.Second)

		// check nik
		verifyNik, err := verifyNIK(token, nik)
		if err != nil {
			fmt.Println("Error verifying NIK:", err)

			continue
		}
		time.Sleep(3 * time.Second)

		// check quota by family id
		customerQuota, err := getCustomerQuota(token, nik, verifyNik.FamilyIDEncrypted)
		if err != nil {
			fmt.Println("Error fetching quota remaining:", err)

			continue
		}
		time.Sleep(3 * time.Second)

		if customerQuota.Daily < DAILY_QUOTA_LIMIT {
			fmt.Printf("Skipping NIK due to insufficient daily quota. NIK: %s\n", nik)

			continue
		}

		// generate transaction
		transaction, err := createTransaction(token, TransactionRequest{
			Products: []ProductOrder{
				{
					ProductID: LPG_UUID,
					Quantity:  QUOTA_PER_TRANSACTION,
				},
			},
			Subsidi: Subsidi{
				Nik:               nik,
				FamilyIDEncrypted: verifyNik.FamilyIDEncrypted,
				Category:          DEFAULT_CATEGORY,
				Nama:              verifyNik.Name,
				ChannelInject:     CHANNEL_INJECT,
				SourceTypeID:      DEFAULT_SOURCE_TYPE_ID,
			},
			Token: verifyNik.Token,
		})
		time.Sleep(3 * time.Second)
		if err != nil {
			fmt.Println("Error creating transaction:", err)

			continue
		}
		fmt.Printf("Transaction created successfully for NIK: %s, Transaction ID: %s\n", nik, transaction.TransactionID)
		quota -= QUOTA_PER_TRANSACTION
	}
}

func readJSONFile(filePath string) ([]string, error) {
	data := []string{}
	file, err := os.Open(filePath)
	if err != nil {
		return data, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&data)

	return data, err
}

func setIdempotency(data *[]string) error {
	file, err := os.Create(IDEMPOTENCY_FILE_PATH)
	if err != nil {
		return fmt.Errorf("error creating idempotency file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	err = encoder.Encode(*data)
	if err != nil {
		return fmt.Errorf("error writing to idempotency file: %w", err)
	}
	fmt.Println("Idempotency file updated successfully.")

	return nil
}

func idempotencyHash(niks []string) map[string]bool {
	idempotency := map[string]bool{}
	for _, nik := range niks {
		idempotency[nik] = true
	}

	return idempotency
}
