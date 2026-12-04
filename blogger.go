package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	// "strings"
	// "golang.org/x/net/html"
)

const (
	bloggerConfigDir = "blogger"
	baseTemplateFile = "base.template.html"
)

func initialiseTemplateContent(configPath string){
	templateBytes, err := os.ReadFile(baseTemplateFile)
	if err != nil{
		log.Fatal(err)
	}
	// fmt.Printf("template bytes: %v", templateBytes)
	err = os.WriteFile(configPath, templateBytes, 0660)

	if err != nil{
		log.Fatal(err)
	}
} 

func main(){
	configDir, err := os.UserConfigDir()
	if err != nil{
		log.Fatal(err)
	}
	
	bloggerConfigPath := filepath.Join(configDir, bloggerConfigDir)
	
	if _, err = os.Stat(bloggerConfigPath); errors.Is(err, os.ErrNotExist){
		err = os.MkdirAll(bloggerConfigPath, 0o777)
		
		if err != nil || os.IsExist(err){
			log.Fatal("Cannot create config directory: ", err)
		}
		
	}

	bloggerConfigFile := filepath.Join(bloggerConfigPath, "blog.template.html")
	_, err = os.Stat(bloggerConfigFile)
	if err != nil{
		if !os.IsExist(err){
			fmt.Printf("%-30v: %v\n", "Creating a new config file in", configDir)
			_, err = os.Create(bloggerConfigFile)
			if err != nil{
				log.Fatal("Cannot create config file: ", err)
			}
			initialiseTemplateContent(bloggerConfigFile)
		}else{
			log.Fatal(err)
		}
	}

	htmlTokenBytes, err := os.ReadFile(bloggerConfigFile)
	if err != nil{
		log.Fatal("Cannot read the HTML file.")
	}
	fmt.Println(string(htmlTokenBytes))
	

	// htmlTokenns := html.NewTokenizer(strings.NewReader())
}