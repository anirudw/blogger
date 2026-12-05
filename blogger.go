package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	// "strings"
	// "github.com/yuin/goldmark"
	// "github.com/yuin/goldmark/text"
	// "github.com/yuin/goldmark/ast"
)

const (
	bloggerConfigDir = "blogger"
	baseTemplateFile = "base.template.html"
	settings 	     = "settings.ini"
)

type Kind int

const (
	Heading Kind = iota
	BlockQuote
	Paragraph
)

type Section struct{
	kind int
	level int
	text string
}

type Blog map[string]Section

func initialiseTemplateContent(configPath string){
	templateBytes, err := os.ReadFile(baseTemplateFile)
	if err != nil{
		log.Fatal(err)
	}	
	err = os.WriteFile(configPath, templateBytes, 0660)

	if err != nil{
		log.Fatal(err)
	}
} 

func processLine(line string, blog Blog){
	index := strings.IndexByte(line, '=')
	if index < 1 {
		log.Fatal("Invalid format in settings.ini")
	}
	key := strings.TrimSpace(line[:index])
	val := strings.TrimSpace(line[index + 1: ])
	
	switch key{
	case "h1":
		section := blog[val]
		section.kind = int(Heading)
		section.level = 1
		blog[val] = section

	case "bq":
		section := blog[val]
		section.kind = int(BlockQuote)
		section.level = 0
		blog[val] = section
	}
}
func initialiseBlogSettings(blog Blog){
	f, err := os.Open(settings)
	if err != nil{
		log.Fatal("Cannot open the settings.ini: ", err)
	}
	defer f.Close()

	scanner := bufio.NewReader(f)

	for{
		line, err := scanner.ReadString('\n')
		if err == io.EOF{
			if  len(line) != 0 {
				processLine(strings.TrimSpace(line), blog)
			}
			break
		}
		processLine(strings.TrimSpace(line), blog)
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

	// Pull in the settings from the settings.ini file.
	blog := make(Blog)
	initialiseBlogSettings(blog)


	// src, err := os.ReadFile("/home/stardust/anirudh/base/blogs/01 On using AI for learning stuff.md")
	// if err != nil{
	// 	log.Fatal("Cannot open markdown file: ", err)
	// }
	// reader := text.NewReader(src)
	// md := goldmark.New()
	// doc := md.Parser().Parse(text.NewReader(src))
	
	// ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error){
	// 	if !entering{
	// 		return ast.WalkContinue, nil
	// 	}

	// 	// switch n.Kind(){
	// 	// case ast.KindHeading:
	// 	// 	h := n.(*ast.Heading)
	// 	// 	h.

	// 	// }

	// 	return
	// })
}