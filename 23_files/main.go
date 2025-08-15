package main

import (
	"fmt"
	"os"
)

func main() {
	// f, err := os.Open("data.txt")

	// if err != nil {
	// 	// fmt.Println("Error : ", err)
	// 	panic(err)
	// }

	// fileInfo, err := f.Stat()
	// if err != nil {
	// 	// fmt.Println("Error : ", err)
	// 	panic(err)
	// }

	// fmt.Println("File name:", fileInfo.Name())
	// fmt.Println("File or folder:", fileInfo.IsDir())
	// fmt.Println("File size:", fileInfo.Size())

	// read file

	// f, err := os.Open("data.txt")

	// if err != nil {
	// 	panic(err)
	// }

	// defer f.Close()

	// buf := make([]byte, 20)

	// d, err := f.Read(buf)

	// if err != nil {
	// 	panic(err)
	// }

	// for i := 0; i < len(buf); i++ {
	// 	fmt.Println("Data:", d, string(buf[i]))
	// }

	// simple way ()
	// data, err := os.ReadFile("data.txt")

	// if err != nil {
	// 	panic(err)
	// }

	// fmt.Println(string(data))

	// read folders

	// dir, err := os.Open("./")

	// if err != nil {
	// 	panic(err)
	// }

	// defer dir.Close()

	// fileInfo, err := dir.Readdir(0)

	// for _, fi := range fileInfo {
	// 	fmt.Println(fi.Name(), "isDir:", fi.IsDir())
	// }

	// create a file

	// f, err := os.Create("newData.txt")

	// if err != nil {
	// 	panic(err)
	// }

	// defer f.Close()

	// normal write
	// f.WriteString("Hi Go")
	// f.WriteString("This will be appended")

	// using slice of bytes
	// bytes := []byte("Hello Golang")
	// f.Write(bytes)

	// reading from source and writing in dest
	// sourceFile, err := os.Open("data.txt")

	// if err != nil {
	// 	panic(err)
	// }

	// defer sourceFile.Close()

	// destFile, err := os.Create("data2.txt")

	// if err != nil {
	// 	panic(err)
	// }
	// defer destFile.Close()

	// // stremming
	// reader := bufio.NewReader(sourceFile)
	// writer := bufio.NewWriter(destFile)

	// for {
	// 	b, err := reader.ReadByte()
	// 	if err != nil {
	// 		// End of file error : so will break the loop
	// 		if err.Error() != "EOF" {
	// 			panic(err)
	// 		}
	// 		break
	// 	}

	// 	e := writer.WriteByte(b)
	// 	if err != nil {
	// 		panic(e)
	// 	}
	// }

	// writer.Flush()

	// fmt.Println("Written to new file!")

	// deleting the file

	err := os.Remove("data2.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("File deleted successfully!")

}
