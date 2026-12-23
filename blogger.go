package main

import (
	"bufio"
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"flag"
	"io/fs"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

const (
	bloggerConfigDir = "blogger"
	bloggerHtmlFile  = "base.template.html"
	bloggerIniFile   = "settings.ini"
)

// sampleTemplateHTML is used to embed the initial configuration. ie. for one time use, for the first
// time the program is installed.
// similarly templateINI is also the initial configuration to pupulate the 
// $XDG_CONFIG_HOME/blogger/settings.ini

//go:embed base.template.html
var sampleTemplateHTML string

// Used to represent the contents of the $XDG_CONFIG_HOME/blogger/base.template.html file.
var templateHTML string

//go:embed settings.ini
var sampleTemplateINI string

var templateINI string

type Section struct{
	id string
	level int
	text []string
}

/*
 Blog can hold the markdown document as a map, the key is any one of {h1, h2, h3, h4, h5, h6 [heading levels], 
 bq [blockquotes], pg [paragraphs]} and each value is a Section.

 markdown => html_id mapping
*/
type Blog map[string]Section

// to map html_id => markdown
type SettingsMap map[string]string

// Generalised function to write default settings/templates to a config file 
// (currently settings.ini and base.template.html) in the user config directory.
func initialiseTemplateContent(configFile, templateString string){
	sampleTemplateBytes := []byte(templateString)
	err := os.WriteFile(configFile, sampleTemplateBytes, 0660)

	if err != nil{
		log.Fatal("Cannot write to config file: ", err)
	}
} 

func setUpConfigFor(fileName, templateFile string) string{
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

	bloggerConfigFile := filepath.Join(bloggerConfigPath, fileName)
	_, err = os.Stat(bloggerConfigFile)
	if err != nil{
		if !os.IsExist(err){
			fmt.Printf("%-30v: %v/\n", "\n\033[1;38;5;100mCreating a new config file in\033", bloggerConfigPath)
			_, err = os.Create(bloggerConfigFile)
			if err != nil{
				log.Fatal("Cannot create config file: ", err)
			}

			// only to be called the first time the program is installed.
			// Manual updation or blogger -u <filepath> is used
			// for any updation of the $XDG_CONFIG_HOME/blogger/base.template.html file.
			initialiseTemplateContent(bloggerConfigFile, templateFile)
		}else{
			log.Fatal(err)
		}
	}

	switch fileName{
	case bloggerHtmlFile:
		templateBytes, err := os.ReadFile(bloggerConfigFile)

		// Global templateHTML is filled with the contents of the config file.
		templateHTML = string(templateBytes)
		if err != nil{
			log.Fatal(err)
		}

	case bloggerIniFile:
		templateBytes, err := os.ReadFile(bloggerConfigFile)

		templateINI = string(templateBytes)
		if err != nil{
			log.Fatal(err)
		}
	}
	
	return bloggerConfigFile
}

func setBlogMeta(settingsKey, settingsVal string, blog Blog, level int){
		section	  	 	 := blog[settingsKey]
		section.id 	 	  = settingsVal
		section.level	  = level
		blog[settingsKey] = section
}

// Sets the blog map with id and level.
// Text is set later
func processSettingsLine(line string, blog Blog)(string, string){
	index := strings.IndexByte(line, '=')
	if index < 1 {
		log.Fatal("Invalid format in settings.ini")
	}
	settingsKey := strings.TrimSpace(line[:index])
	settingsVal := strings.TrimSpace(line[index + 1: ])
	
	switch settingsKey{
	case "h1":
		setBlogMeta(settingsKey, settingsVal, blog, 1)
	}

	if settingsKey == "bq" || settingsKey == "pg"{
		setBlogMeta(settingsKey, settingsVal, blog, 0)
	}

	return settingsKey, settingsVal
}

func initialiseBlogSettings(blog Blog, tagMap SettingsMap){
	bloggerConfigFile := setUpConfigFor(bloggerIniFile, sampleTemplateINI)
	f, err := os.Open(bloggerConfigFile)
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
				key, val   := processSettingsLine(strings.TrimSpace(line), blog)
				tagMap[strings.ReplaceAll(val, "\"", "")] = key
			}
			break
		}
		key, val   := processSettingsLine(strings.TrimSpace(line), blog)
		tagMap[strings.ReplaceAll(val, "\"", "")] = key
	}
	
}

func processMDDocument(mdFilePath string, root *html.Node, outputDir string){
	blog := make(Blog)
	tagMap := make(SettingsMap)
	initialiseBlogSettings(blog, tagMap)

	root, err := html.Parse(strings.NewReader(templateHTML))
	if err != nil{
		log.Fatal("Cannot parse html: ", err)
	}
	// Set the blog text
	src, err := os.ReadFile(mdFilePath)
	if err != nil{
		log.Fatal(err)
	}
	md := goldmark.New()
	doc := md.Parser().Parse(text.NewReader(src))

	// Use the goldmark parser to populate the internal Blog structure with the text content it holds. 
	// Currently we assume the markdown blog does not have nested structures.
	setBlogText(blog, src, doc)
	processHTMLDocument(root, tagMap, blog)
	
	var htmlBuff bytes.Buffer
	if err := html.Render(&htmlBuff, root); err != nil{
		log.Fatal(err)
	}
	err = os.MkdirAll(outputDir, 0o755)
	if err != nil{
		log.Fatal(err)
	}

	htmlFileName := strings.ReplaceAll(filepath.Base(mdFilePath), ".md", ".html")
	htmlFilePath := filepath.Join(outputDir, htmlFileName)
	if err = os.WriteFile(htmlFilePath, htmlBuff.Bytes(), 0o644); err != nil{
		panic("Cannot write the output to temp.html")
	}

	fmt.Printf("\033[1;38;5;100mConverting\033[0m %v → %v\n", mdFilePath, htmlFileName)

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

func setBlogText(blog Blog, src []byte, doc ast.Node){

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

func setText(key string, blog Blog, text string){
	section := blog[key]
	section.text = append(section.text, text)
	blog[key] = section
}

// set html text for singular elements, ie; those with len(section.text) == 1 and 
// section.text[0] for others (paragraphs)
func setInitialHTMLText(node *html.Node, section Section) {  
	if node.Type == html.TextNode{

		node.Data = section.text[0]
	}

	for child := node.FirstChild; child != nil; child = child.NextSibling{
		setInitialHTMLText(child, section)
	}
}

func processHTMLDocument(node *html.Node, tagMap SettingsMap, blog Blog){
	if node.Type == html.ElementNode{
		attrs := node.Attr

		for _, attr := range attrs{
			val, ok := tagMap[attr.Val] // val is assigned as the key of the blog map
			if ok && attr.Key == "class"{
				setInitialHTMLText(node, blog[val])
				if len(blog[val].text) > 1{
					parent := node.Parent
					flag := true
					for _, sectionText := range blog[val].text{
						if flag{
							// skip the first sectionText because it has already been set by setInitialHTML
							flag = false
							continue
						}
						var attributes []html.Attribute
						
						for _, attr := range node.Attr{
							attributes = append(attributes, html.Attribute{Key:attr.Key, Val: attr.Val})
						}
						newElem := &html.Node{
							Type: html.ElementNode,
							Data: node.Data,
						}
		
						newTextNode := &html.Node{
							Type: html.TextNode,
							Data: sectionText ,
						}
						newElem.AppendChild(newTextNode)
						parent.AppendChild(newElem)
					}

				}

			}
		}
	}

	for child := node.FirstChild; child != nil; child = child.NextSibling{
		processHTMLDocument(child, tagMap, blog )
	}
}

func find(root, ext string) []string {
   var a []string
   filepath.WalkDir(root, func(s string, d fs.DirEntry, e error) error {
      if e != nil { return e }
      if filepath.Ext(d.Name()) == ext {
         a = append(a, s)
      }
      return nil
   })
   return a
}


func main(){
	
	setUpConfigFor(bloggerHtmlFile, sampleTemplateHTML)

	// Pull in the settings from the settings.ini file and populate the blog map using the 
	// markdown blog.

	// updateTemplate := flag.String("u", "", "Path to the HTML file to be saved as '$XDG_CONFIG_HOME/blogger/base.template.html'")
	inPtr := flag.String("i", "", "Path to the directory whose HTML files are to be converted to the blog.")
	outPtr := flag.String("o", ".", "Path to the output directory where the blog.html are to be placed.")
	helpPtr := flag.Bool("help",false, "Print this message.")

	// Set a custom usage function
    flag.Usage = func() {
		fmt.Fprintf(os.Stdout, "\033[1;38;5;100mUsage of blogger:\033[0m\n",)
        flag.PrintDefaults()
    }

    flag.Parse()

	// if no arguments are provided, print the help message.
	if len(os.Args) < 2{
		flag.Usage()
	}else if *helpPtr == true || *inPtr == "" || *outPtr == ""{
		flag.Usage()
	}else{
		inputDir, err := os.Getwd()
		if err != nil{
			log.Fatal("Cannot find the current working directory: ", err)		
		}

		if *inPtr != "."{
			inputDir = *inPtr
		}

		outputDir, err := os.Getwd()
		if err != nil{
			log.Fatal("Cannot find the current working directory: ", err)		
		}
		if *outPtr != "."{
			outputDir = *outPtr
		}

		fmt.Printf("\n\033[1;38;5;100m%-16s:\033[0m %v\n\033[1;38;5;100m%-16s:\033[0m %v\n\n", "Input directory", inputDir,"Output Directory", outputDir)
		root, err := html.Parse(strings.NewReader(templateHTML))
		if err != nil{
			log.Fatal("Cannot parse html: ", err)
		}

		// Pull files with .md extension
		for _, s := range find(inputDir, ".md"){
			processMDDocument(s, root, outputDir)
		}

	}
	
}



/*
	 TEMPORARY UTILITY FUNCTIONS LIVE BELOW
*/

// func printBlog(blog Blog){
// 	fmt.Printf("-------------------------\n")
// 	fmt.Printf("Blog\n")
// 	fmt.Printf("-------------------------\n")
// 	for key := range blog{
// 		fmt.Printf("%v => %v\n", key, blog[key])
// 	}
// }

// func printTagMap(tagMap SettingsMap){
// 	fmt.Printf("-------------------------\n")
// 	fmt.Printf("tagMap\n")
// 	fmt.Printf("-------------------------\n")
// 	for key := range tagMap{
// 		fmt.Printf("tagMap[%v]=%v\n", key, tagMap[key])
// 	}
// }

// func printRenderedHTML(htmlString string){
// 	fmt.Printf("-------------------------\n")
// 	fmt.Printf("HTML\n")
// 	fmt.Printf("-------------------------\n")
// 	fmt.Println(htmlString)
// 	fmt.Println()

// }

// Collect HTML Text from a text node and its children recursively
// var count int = 1
// func setAndCollectHTMLText(node *html.Node, buf *bytes.Buffer){
// 	fmt.Printf("node.Type = %v\n", node.Type)
// 	if node.Type == html.TextNode{
// 		node.Data = strconv.Itoa(count)
// 		count += 1
// 		buf.WriteString(node.Data)
// 	}

// 	for c := node.FirstChild; c != nil; c = c.NextSibling{
// 		setAndCollectHTMLText(c, buf)
// 	}
// }