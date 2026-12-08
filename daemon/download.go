package main

import (
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/viper"
)

func Download() {

	res, err := http.Get("https://4b0dq407n5.execute-api.eu-central-1.amazonaws.com/Production/prayers?City=" + strings.Replace(viper.GetString("City"), " ", "%20", 1))

	if err != nil {
		log.Println(err)
		return
	}

	city, err := io.ReadAll(res.Body)
	res.Body.Close()

	if err != nil {
		log.Println(err)
		return
	}

	err = os.WriteFile("city.json", city, 0665)

	if err != nil {
		log.Println(err)
		return
	}

	log.Println("Finished download")
}
