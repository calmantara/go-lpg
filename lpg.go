package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func verifyNIK(token string, nik string) (VerifyNik, error) {
	url := fmt.Sprintf("https://api-map.my-pertamina.id/customers/v2/verify-nik?nationalityId=%s", nik)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error creating request:", err)
		return VerifyNik{}, err
	}

	req.Header.Set("accept", "application/json, text/plain, */*")
	req.Header.Set("accept-language", "en-US,en;q=0.5")
	req.Header.Set("authorization", "Bearer "+token)
	req.Header.Set("origin", "https://subsiditepatlpg.mypertamina.id")
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", "https://subsiditepatlpg.mypertamina.id/")
	req.Header.Set("sec-ch-ua", `"Not)A;Brand";v="8", "Chromium";v="138", "Brave";v="138"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "cross-site")
	req.Header.Set("sec-gpc", "1")
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error making request:", err)
		return VerifyNik{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode > 299 {
		fmt.Println("Error: received status code", resp.StatusCode)
		return VerifyNik{}, fmt.Errorf("received status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return VerifyNik{}, err
	}

	// transform to model
	response := struct {
		Response
		Data VerifyNik `json:"data"`
	}{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		fmt.Println("Error unmarshalling response:", err)
	}

	return response.Data, nil
}

func getAvailableStock(token string) (int, error) {
	url := "https://api-map.my-pertamina.id/general/v2/products"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error creating request:", err)
		return 0, err
	}

	req.Header.Set("accept", "application/json, text/plain, */*")
	req.Header.Set("accept-language", "en-US,en;q=0.5")
	req.Header.Set("authorization", "Bearer "+token)
	req.Header.Set("origin", "https://subsiditepatlpg.mypertamina.id")
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", "https://subsiditepatlpg.mypertamina.id/")
	req.Header.Set("sec-ch-ua", `"Not)A;Brand";v="8", "Chromium";v="138", "Brave";v="138"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "cross-site")
	req.Header.Set("sec-gpc", "1")
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error making request:", err)
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode > 299 {
		fmt.Println("Error: received status code", resp.StatusCode)
		return 0, fmt.Errorf("received status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return 0, err
	}

	// transform to model
	response := struct {
		Response
		Data Product `json:"data"`
	}{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		fmt.Println("Error unmarshalling response:", err)
		return 0, err
	}

	return response.Data.StockAvailable, nil
}

func getCustomerQuota(token string, nik string, familyID string) (QuotaRemaining, error) {
	customerType := "Rumah+Tangga"

	url := fmt.Sprintf("https://api-map.my-pertamina.id/general/v4/customers/%s/quota?familyId=%s&customerType=%s", nik, familyID, customerType)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error creating request:", err)
		return QuotaRemaining{}, err
	}

	req.Header.Set("accept", "application/json, text/plain, */*")
	req.Header.Set("accept-language", "en-US,en;q=0.5")
	req.Header.Set("authorization", "Bearer "+token)
	req.Header.Set("origin", "https://subsiditepatlpg.mypertamina.id")
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", "https://subsiditepatlpg.mypertamina.id/")
	req.Header.Set("sec-ch-ua", `"Not)A;Brand";v="8", "Chromium";v="138", "Brave";v="138"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "cross-site")
	req.Header.Set("sec-gpc", "1")
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error making request:", err)
		return QuotaRemaining{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode > 299 {
		fmt.Println("Error: received status code", resp.StatusCode)
		return QuotaRemaining{}, fmt.Errorf("received status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return QuotaRemaining{}, err
	}

	// transform to model
	response := struct {
		Response
		Data struct {
			Quota QuotaRemaining `json:"quotaRemaining"`
		} `json:"data"`
	}{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		fmt.Println("Error unmarshalling response:", err)
		return QuotaRemaining{}, err
	}

	return response.Data.Quota, nil
}

func createTransaction(token string, transactionData TransactionRequest) (TransactionResponse, error) {
	url := "https://api-map.my-pertamina.id/general/v2/transactions"
	payload, err := json.Marshal(transactionData)
	if err != nil {
		fmt.Println("Error marshalling transaction data:", err)
		return TransactionResponse{}, err
	}

	req, err := http.NewRequest("POST", url, io.NopCloser(bytes.NewReader(payload)))
	if err != nil {
		fmt.Println("Error creating request:", err)
		return TransactionResponse{}, err
	}

	req.Header.Set("accept", "application/json, text/plain, */*")
	req.Header.Set("accept-language", "en-US,en;q=0.7")
	req.Header.Set("authorization", "Bearer "+token)
	req.Header.Set("content-type", "application/json")
	req.Header.Set("origin", "https://subsiditepatlpg.mypertamina.id")
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", "https://subsiditepatlpg.mypertamina.id/")
	req.Header.Set("sec-ch-ua", `"Not)A;Brand";v="8", "Chromium";v="138", "Brave";v="138"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"macOS"`)
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "cross-site")
	req.Header.Set("sec-gpc", "1")
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error making request:", err)
		return TransactionResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode > 299 {
		fmt.Println("Error: received status code", resp.StatusCode)
		return TransactionResponse{}, fmt.Errorf("received status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return TransactionResponse{}, err
	}

	// transform to model
	response := struct {
		Response
		Data TransactionResponse `json:"data"`
	}{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		fmt.Println("Error unmarshalling response:", err)
		return TransactionResponse{}, err
	}

	return response.Data, nil
}
