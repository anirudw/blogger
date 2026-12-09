///////////// Work in Progress /////////////
# Blogger

A command line utility to batch convert blogs written in Markdown to HTML files following an html template. Make one html file that works for a blog and convert markdown blogs to that template easily.

## What is what

`settings.ini` represents the kind of the content of the blog as it maps to the required class / id in `base.template.html` as key value pairs. Blogger supports heading 6 heading levels mapped by `h1`...`h6` in html notation, `pg` for paragraphs, `bq` for block quotes. A sample ini that works with the `base.template.html` is shipped as default.

`base.template.html` holds my blog template, for now. Contents of it and `settings.ini` are copied into `$HOME/.config/blogger/base.template.html`.

1. The template needs to have an empty line or line break ('`\n`') between significant tags. 
    ie. in the template we shall have:
    ```html
    <p class="blog-title">    
    </p>
    ``` 

    and not 
    ```html
    <p class="blog-title"></p>
    ```
2. We assume the html output to be produce is not nested and is flat. See the `base.template.html` for the acceptable template style.