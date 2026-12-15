package main
import "fmt"
import "os"
import "strconv"
import "bufio"
import "strings"


func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    sc := bufio.NewScanner(os.Stdin)
    sc.Scan()
    
    data1 := sc.Text()
    array1 := strings.Split(data1," ")
    A , _ := strconv.Atoi(array1[0])
    B , _ := strconv.Atoi(array1[1])
    C , _ := strconv.Atoi(array1[2])
    N := 0
    N += A 
    N *= B 
    N %= C
    
    fmt.Println(N)
}