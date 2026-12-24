# Blogger

A command line utility to batch convert blogs written in Markdown to HTML files following an html template. Make one html file that works for a blog and convert markdown blogs to that template easily.

## How to use

There are two configuration files expected by blogger: settings.ini and base.template.html in the `$XDG_CONFIG_HOME/blogger/` folder. On the first installation of the utility: it creates the said config folder and sets both the files with the contents of the files of the same name found in the project root.

### More about the config files:

1. `settings.ini` : It is a flat key-value store where key maps to the markdown and value to the class identifier in the html where the corresponding key shall be placed. Keys can be one of `h1`...`h6` (representing the standard heading levels in the markdown), `bq` (block quotes) or `pg` (paragraph).
2. `base.template.html` : 
It is an html file, that is used as a template for the html to be generated. The template needs to have an empty line or line break (`\n`) between significant tags. 
    ie. in the template we shall have:
    
```html
    <p class="blog-title">    
    </p>
``` 

and not 

```html
    <p class="blog-title"></p>
```

see the `settings.ini` and `base.template.html` which is compatible with it, to get an idea on how to create your own.

## Limitations

1. Only flat and simple markdowns can be converted into html. The project was mainly developed to solve one of my personal pain points, so the template is highly optimised for my workflow.
2. No support for image or video or other multimedia content.

## How to run from source:

```go
go run blogger.go -i ./example/ -o ./exampleout/
```

## Usage

```console
blogger <flag> <arg>
```
flags:
```
  -help
    Print this message.

  -i <string argument is expected>
    Path to the directory whose HTML files are to be converted to the blog.


  -o <string argument is expected>
    Path to the output directory where the blog.html are to be placed. (default ".")
```

## Acknowledgments

- [goldmark](https://github.com/yuin/goldmark) by [Yusuke Inuzuka](https://github.com/yuin) — [MIT License](https://github.com/yuin/goldmark/blob/v2/LICENSE)
- [golang.org/x/net](https://github.com/golang/net) by [The Go Authors](https://go.dev/) — [BSD-3-Clause](https://github.com/golang/net/blob/master/LICENSE)