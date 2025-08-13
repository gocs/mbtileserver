package main

//go:generate npm i --prefix handlers/templates/static
//go:generate npm run build --prefix handlers/templates/static
//go:generate go build -a -o ./mbtileserver .
