package main

import (
	"github.com/sirupsen/logrus"
	"holidays/server/router"
	"os"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	addr := ":" + os.Getenv("PORT")
	if addr == "" {
		addr = ":8080"
	}
	logrus.Infof("Starting server")
	server := router.InitRouter()
	serverError := server.Run(addr)
	if serverError != nil {
		logrus.Fatalf("Server error: %v", serverError)
	}
}
