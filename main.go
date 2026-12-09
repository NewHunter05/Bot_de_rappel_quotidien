package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

type Meteo struct {
	Daily Journee `json:"daily"`
}

type Journee struct {
	TempMin []float64 `json:"temperature_2m_min"`
	TempMax []float64 `json:"temperature_2m_max"`
	Pluie   []float64 `json:"precipitation_probability_max"`
}

type MessageDiscord struct {
	Content string  `json:"content,omitempty"`
	Embeds  []Embed `json:"embeds"`
}

type Embed struct {
	Title string `json:"title"`
	Color int    `json:"color"`
}

func main() {
	// 1. Récupère la valeur de DISCORD_WEBHOOK_URL dans une variable "url"
	url := os.Getenv("DISCORD_WEBHOOK_URL")
	// 2. Si url est vide, arrête le programme avec un message
	if url == "" {
		log.Fatal("La variable DISCORD_WEBHOOK_URL n'est pas définie")
	}
	// 3. Sinon, affiche que c'est bon (sans afficher l'URL)
	fmt.Println("URL chargée ✅")

	meteoURL := "https://api.open-meteo.com/v1/forecast?latitude=44.84&longitude=-0.58&daily=temperature_2m_min,temperature_2m_max,precipitation_probability_max&timezone=Europe/Paris&forecast_days=1"
	// 1. Envoie la requête GET
	resp, err := http.Get(meteoURL)
	if err != nil {
		log.Fatal("Erreur météo :", err)
	}
	defer resp.Body.Close()
	// 2. Lis tout le contenu de la réponse
	donnees, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("Erreur de lecteur :", err)
	}
	// 3. Affiche-le en texte
	var meteo Meteo
	err = json.Unmarshal(donnees, &meteo)
	if err != nil {
		log.Fatal("Erreur JSON :", err)
	}
	// Amélioration a) : on vérifie que la météo n'est pas vide
	if len(meteo.Daily.TempMin) == 0 || len(meteo.Daily.TempMax) == 0 || len(meteo.Daily.Pluie) == 0 {
		log.Fatal("Pas de données météo reçues")
	}

	fmt.Println("Min :", meteo.Daily.TempMin[0])
	fmt.Println("Max :", meteo.Daily.TempMax[0])
	fmt.Println("Pluie :", meteo.Daily.Pluie[0])
	texte := fmt.Sprintf("🌤 Bonjour ! Météo à Bordeaux aujourd'hui\nMin %.0f °C · Max %.0f °C · Pluie %v %%", meteo.Daily.TempMin[0], meteo.Daily.TempMax[0], meteo.Daily.Pluie[0])

	// 1. Range le texte dans la struct
	msg := MessageDiscord{
		Embeds: []Embed{
			{Title: texte, Color: 0x3498DB},
		},
	}
	// 2. Transforme la struct en JSON
	corpsJSON, err := json.Marshal(msg)
	if err != nil {
		log.Fatal("Erreur JSON :", err)
	}
	// 3. Envoie à Discord
	resp, err = http.Post(url, "application/json", bytes.NewReader(corpsJSON))
	if err != nil {
		log.Fatal("Erreur d'envoi :", err)
	}
	defer resp.Body.Close()
	// Amélioration b) : on vérifie que Discord a accepté le message (204 = OK)
	if resp.StatusCode >= 300 {
		log.Fatal("Discord a refusé le message, code : ", resp.StatusCode)
	}
	fmt.Println("Message envoyé ✅")
	fmt.Println(texte)
}
