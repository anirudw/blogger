![Project Status: WIP](https://www.repostatus.org/badges/latest/wip.svg)
# Blogger

A command line utility to batch convert blogs written in Markdown to HTML files following an html template. Make one html file that works for a blog and convert markdown blogs to that template easily.

## Set up

`settings.ini` represents the kind of the content of the blog as it maps to the required class / id in `base.template.html` as key value pairs. Blogger supports heading 6 heading levels mapped by `h1`...`h6` in html notation, `pg` for paragraphs, `bq` for block quotes.  

`base.template.html` holds my blog template, for now. Its contents are copied into `$HOME/.config/blogger/base.template.html`.