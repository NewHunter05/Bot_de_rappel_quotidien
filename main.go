package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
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

	// Nouveau : on choisit le jour selon l'heure à Paris.
	// Après midi -> prévisions de demain (case [1]).
	// Avant midi -> prévisions d'aujourd'hui (case [0]).
	// Comme ça, si GitHub envoie le message du soir en retard, après minuit,
	// il donne quand même la météo du bon jour.
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		log.Fatal("Fuseau horaire introuvable :", err)
	}
	jour := 0
	salutation := "🌤 Bonjour ! Météo à Bordeaux aujourd'hui"
	if time.Now().In(paris).Hour() >= 12 {
		jour = 1
		salutation = "🌙 Bonsoir ! Météo à Bordeaux demain"
	}

	// forecast_days=2 : la case [0] = aujourd'hui, la case [1] = demain
	meteoURL := "https://api.open-meteo.com/v1/forecast?latitude=44.84&longitude=-0.58&daily=temperature_2m_min,temperature_2m_max,precipitation_probability_max&timezone=Europe/Paris&forecast_days=2"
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
	// On vérifie qu'il y a bien 2 jours de données
	if len(meteo.Daily.TempMin) < 2 || len(meteo.Daily.TempMax) < 2 || len(meteo.Daily.Pluie) < 2 {
		log.Fatal("Pas assez de données météo reçues")
	}

	fmt.Println("Min :", meteo.Daily.TempMin[jour])
	fmt.Println("Max :", meteo.Daily.TempMax[jour])
	fmt.Println("Pluie :", meteo.Daily.Pluie[jour])
	texte := fmt.Sprintf("%s\nMin %.0f °C · Max %.0f °C · Pluie %v %%", salutation, meteo.Daily.TempMin[jour], meteo.Daily.TempMax[jour], meteo.Daily.Pluie[jour])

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
	// On vérifie que Discord a accepté le message (204 = OK)
	if resp.StatusCode >= 300 {
		log.Fatal("Discord a refusé le message, code : ", resp.StatusCode)
	}
	fmt.Println("Message envoyé ✅")
	fmt.Println(texte)
}
