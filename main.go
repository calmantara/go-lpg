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
	DAILY_QUOTA_LIMIT     = 3                  // daily quota limit
	QUOTA_PER_TRANSACTION = 1                  // quota per transaction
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
		if quota <= 0 {
			fmt.Println("Daily quota limit reached.")

			break
		}

		// set idempotency
		idempotency = append(idempotency, nik)
		hash[nik] = true

		if hash[nik] {
			continue // skip if already processed
		}

		// check nik
		verifyNik, err := verifyNIK(token, nik)
		if err != nil {
			fmt.Println("Error verifying NIK:", err)

			continue
		}
		_ = verifyNik // use the verifyNik response if needed

		// check quota by family id
		quota, err := getCustomerQuota(token, nik, verifyNik.FamilyIDEncrypted)
		if err != nil {
			fmt.Println("Error fetching quota remaining:", err)

			continue
		}

		if quota.Daily < DAILY_QUOTA_LIMIT {
			fmt.Printf("Skipping NIK due to insufficient daily quota. NIK: %s\n", nik)

			continue
		}

		time.Sleep(5 * time.Second) // wait 5 seconds before each request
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
