package main
import "fmt"
import "os"
import "bufio"


func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    sc := bufio.NewScanner(os.Stdin)
    sc.Scan()
    s := sc.Text()
    ans := "Bonenkai at " + s
    fmt.Println(ans)
}