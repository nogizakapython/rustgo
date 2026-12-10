package main
import "fmt"
import "strconv"
import "os"
import "bufio"
import "strings"


func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    sc := bufio.NewScanner(os.Stdin)
    sc.Scan()
    data := sc.Text()
    array1 := strings.Split(data," ")
    a,_ := strconv.Atoi(array1[0])
    b,_ := strconv.Atoi(array1[1])
    c,_ := strconv.Atoi(array1[2])
    ans1 := a * a 
    ans2 := b * b + c * c
    fmt.Println(strconv.Itoa(ans1) + " " + strconv.Itoa(ans2))
}