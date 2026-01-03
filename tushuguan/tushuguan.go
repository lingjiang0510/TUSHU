package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Book struct {
	Title   string `json:"Title"`
	Author  string `json:"Author"`
	Subject string `json:"Subject"`
	Page    int    `json:"Page"`
}

var book = make(map[string]Book)

const path = "book.json"

func ShowMenu() {
	fmt.Println("------图书馆管理系统-------")
	fmt.Println("1.存入书籍")
	fmt.Println("2.列出所有书籍")
	fmt.Println("3.查询所有书籍")
	fmt.Println("4.更新书籍")
	fmt.Println("5.删除书籍")
}
func Getinput(n string) string {
	fmt.Print(n)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}
func SaveData() error {
	data, err := json.MarshalIndent(book, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
func LoadData() error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	err = json.Unmarshal(data, &book)
	if err != nil {
		return err
	}
	fmt.Println("图书馆管理系统加载成功")
	return nil
}
func AddBook() {
	title := Getinput("请输入书籍名")
	if title == "" {
		fmt.Println("书名没有，请输入书名")
		return
	}
	author := Getinput("请输入作者名")
	if author == "" {
		fmt.Println("作者名不为空")
		return
	}
	subject := Getinput("请输入主题")
	if subject == "" {
		fmt.Println("主题不为空")
	}
	page := Getinput("请输入页数")
	pagestr, err := strconv.Atoi(page)
	if err != nil {
		fmt.Println("输入的页数无效")
	}
	if page == "" {
		fmt.Println("页数不为空")
		return
	}
	if pagestr < 1 {
		fmt.Println("页面不为负数")
		return
	}
	books := Book{
		Title:   title,
		Author:  author,
		Subject: subject,
		Page:    pagestr,
	}
	book[title] = books
	fmt.Println("图书加载成功")

}
func deleteBook() {
	title := Getinput("请输入要删除的书籍")
	if _, ok := book[title]; !ok {
		fmt.Println("书籍不存在")
		return
	}
	delete(book, title)
	fmt.Println("书籍删除成功")
}
func UpdateBook() { // 修正7：移除冗余参数

	title := Getinput("请输入要修改的书籍名：")
	if title == "" {
		fmt.Println("修改书名不能为空")
		return
	}

	bookInfo, exists := book[title]
	if !exists {
		fmt.Println("书籍不存在，无法修改")
		return
	}
	fmt.Printf("当前书名: %s\n,作者：%s", bookInfo.Title, bookInfo.Author)
	titlestr := Getinput("请输入新的书名")
	author := Getinput("请输入新的作者")
	if titlestr == "" {
		fmt.Println("书名不为空")
	} else {
		bookInfo.Title = titlestr
	}
	if bookInfo.Author == "" {
		fmt.Println("作者名不为空")
	} else {
		bookInfo.Author = author
	}
	book[title] = bookInfo
	fmt.Println("书籍更新成功")
}
func QueryBook() {
	title := Getinput("请输入要查询的书籍")
	bookinfo, exists := book[title]
	if !exists {
		fmt.Println("该书籍不存在")
	}
	fmt.Printf("书籍:%s,作者:%s\n,主题：%s", bookinfo.Title, bookinfo.Author, bookinfo.Subject)
}
func ShowAllBook() {
	if len(book) == 0 {
		fmt.Println("请存入书籍")
		return
	}
	fmt.Println("所有书籍信息")
	for _, bookinfo := range book {
		fmt.Printf("书籍:%s,作者:%s\n,主题：%s\n,页码：%d", bookinfo.Title, bookinfo.Author, bookinfo.Subject, bookinfo.Page)
	}
}
func Data() {
	fmt.Println("数据加载成功")
}
func main() {
	err := LoadData()
	if err != nil {
		fmt.Println("数据加载失败")
	} else {
		fmt.Println("数据加载成功")
	}
	for {
		ShowMenu()
		choice := Getinput("请输入功能代码")
		switch choice {
		case "1":
			{
				AddBook()
			}
		case "2":
			{
				ShowAllBook()
			}
		case "3":
			{
				QueryBook()
			}
		case "4":
			{
				UpdateBook()
			}
		case "5":
			{
				deleteBook()
			}
			fmt.Println("已退出系统，感谢使用！")
			return
		default:
			fmt.Println("无效的选择，请重新输入！")
		}
		err := SaveData()
		if err != nil {
			return
		}
	}
}
