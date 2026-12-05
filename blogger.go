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

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

const (
	bloggerConfigDir = "blogger"
	baseTemplateFile = "base.template.html"
	settings 	     = "settings.ini"
)

type Kind int


type Section struct{
	id string
	level int
	text []string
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

func processLine(line string, blog Blog) (string, string){
	index := strings.IndexByte(line, '=')
	if index < 1 {
		log.Fatal("Invalid format in settings.ini")
	}
	key := strings.TrimSpace(line[:index])
	val := strings.TrimSpace(line[index + 1: ])
	
	switch key{
	case "h1":
		section := blog[key]
		section.id = val
		section.level = 1
		blog[key] = section

	case "bq":
		section := blog[key]
		section.id = val
		section.level = 0
		blog[key] = section
	}

	return key, val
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
			// Last line may not have a trailing \n, the check below handles it.
			if  len(line) != 0 {
				processLine(strings.TrimSpace(line), blog)
			}
			break
		}
		processLine(strings.TrimSpace(line), blog)
	}

}

func collectText(n ast.Node, src []byte) string{
	var sb strings.Builder
	 _ = ast.Walk(n, func(child ast.Node, entering bool)(ast.WalkStatus, error){
		if !entering{
			return ast.WalkContinue, nil
		}
		if t, ok := child.(*ast.Text); ok{
			sb.Write(t.Segment.Value(src))
		}
		return ast.WalkContinue, nil
	 })

	return sb.String()
}

func setText(key string, blog Blog, text string){
	section := blog[key]
	section.text = append(section.text, text)
	blog[key] = section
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

	src, err := os.ReadFile("/home/stardust/anirudh/base/blogs/01 On using AI for learning stuff.md")
	if err != nil{
		log.Fatal("Cannot open markdown file: ", err)
	}
	md := goldmark.New()
	doc := md.Parser().Parse(text.NewReader(src))
	
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error){
		if !entering{
			return ast.WalkContinue, nil
		}

		switch node := n.(type){
		case *ast.Heading:
			key := fmt.Sprintf("h%v",node.Level)
			text := collectText(node, src)
			setText(key, blog, text)

		case *ast.Blockquote:
			text := collectText(node, src)
			setText("bq", blog, text)
			
		case *ast.Paragraph:
			// If the parent of the paragraph is block quote, it can lead to block quote showing up in the
			// paragraphs list. The following check avoids it
			
			if node.Parent().Kind() == ast.KindBlockquote{
				return ast.WalkSkipChildren, nil
			} 
			text := collectText(node, src)
			setText("pg", blog, text)
		}
		return ast.WalkContinue, nil

	})

}