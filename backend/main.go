package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

// --- CONFIGURATION ---
const (
	// Using the Thinking model as requested previously
	ModelName = "gemini-3-pro-preview" 
	BaseURL   = "https://generativelanguage.googleapis.com/v1beta/models/" + ModelName + ":generateContent"
)

func main() {
	loadEnv()

	if os.Getenv("GEMINI_API_KEY") == "" {
		log.Fatal("Error: GEMINI_API_KEY not found in .env file")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/process-text", handleText)
	mux.HandleFunc("/process-audio", handleAudio)

	handler := enableCORS(mux)

	port := os.Getenv("PORT")
	if port == "" { port = "8080" }
	
	fmt.Printf("Backend running on http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

// --- HANDLERS ---

func handleText(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Query string `json:"query"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// For text mode, we just pass the query as the prompt
	response, err := callGemini(req.Query, nil)
	if err != nil {
		http.Error(w, "AI Error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"response": response})
}

func handleAudio(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Parse Multipart Form (25MB limit)
	r.ParseMultipartForm(25 << 20)

	// 2. Get the File
	file, _, err := r.FormFile("audio")
	if err != nil {
		http.Error(w, "Audio file is required", http.StatusBadRequest)
		return
	}
	defer file.Close()

	fileBytes, _ := io.ReadAll(file)

	// 3. Get the Custom Prompt (Instruction)
	userPrompt := r.FormValue("prompt")
	if strings.TrimSpace(userPrompt) == "" {
		userPrompt = "Transcribe this audio and provide a detailed summary." // Default
	}

	// 4. Call Gemini
	response, err := callGemini(userPrompt, fileBytes)
	if err != nil {
		http.Error(w, "AI Error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"response": response})
}

// --- GEMINI CLIENT ---

func callGemini(textPrompt string, audioData []byte) (string, error) {
	parts := []map[string]interface{}{}
	
	// If Audio exists, add it first
	if len(audioData) > 0 {
		parts = append(parts, map[string]interface{}{
			"inline_data": map[string]string{
				"mime_type": "audio/mp3", 
				"data":      base64.StdEncoding.EncodeToString(audioData),
			},
		})
	}

	// Add the text prompt (Instruction)
	parts = append(parts, map[string]interface{}{
		"text": textPrompt,
	})

	payload := map[string]interface{}{
		"contents": []interface{}{
			map[string]interface{}{
				"role": "user",
				"parts": parts,
			},
		},
		"generationConfig": map[string]interface{}{
			"thinkingConfig": map[string]interface{}{
				"thinkingLevel": "HIGH",
			},
		},
	}

	return sendToGemini(payload)
}

func sendToGemini(payload interface{}) (string, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	jsonData, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", BaseURL+"?key="+apiKey, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil { return "", err }
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API Error %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil { return "", err }

	if len(result.Candidates) > 0 && len(result.Candidates[0].Content.Parts) > 0 {
		return result.Candidates[0].Content.Parts[0].Text, nil
	}
	return "No response content", nil
}

// --- UTILS ---

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loadEnv() {
	file, err := os.Open(".env")
	if err != nil { return }
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") { continue }
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			os.Setenv(parts[0], parts[1])
		}
	}
}