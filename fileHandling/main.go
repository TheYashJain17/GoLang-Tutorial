package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	file, err := os.Open("example.txt")

	if err != nil {

		fmt.Println("Getting Error In File Reading", err)
		panic(err)

	}
	fileInfo, err := file.Stat()

	if err != nil {

		fmt.Println("Getting Error In File Reading", err)
		panic(err)
	}

	fmt.Println(fileInfo)

	defer file.Close()

	bufferArr := make([]byte, fileInfo.Size())

	content, err := file.Read(bufferArr)

	if err != nil {

		fmt.Println("Getting Error In File Reading", err)
		panic(err)
	}

	fmt.Println("File Content length", content)

	fileContent := []string{}

	for i := 0; i < len(bufferArr); i++ {

		fileContent = append(fileContent, string(bufferArr[i]))

	}

	fmt.Println("The final content we are getting is", fileContent)

	fileData, err := os.ReadFile("example.txt")

	if err != nil {

		fmt.Println("Getting Error In File Reading", err)
		panic(err)
	}

	fmt.Println("Reading file2", string(fileData))

	//Read folders

	dir, err := os.Open("../")

	if err != nil {

		fmt.Println("Getting Error In Folder Reading", err)
		panic(err)
	}

	defer dir.Close()

	files, err := dir.ReadDir(0) //provide 0 or less than 0 for getting all the files ,else if provide 1 or 2 then only we will get 1 or2 files depending upon files available

	if err != nil {

		fmt.Println("Getting Error In Folder Reading", err)
		panic(err)
	}

	fmt.Println("Reading files from dir", files)

	for index, f := range files {

		fmt.Println("At index", index, "The file is", f.Name())

	}

	//create a file

	createdFile, err := os.Create("example2.txt")

	if err != nil {

		fmt.Println("Getting Error In Creating file", err)
		panic(err)
	}

	defer createdFile.Close()

	createdFile.WriteString("GoodBye World Writiing From main.go") //this will create the file and will write the data inside it which we have provided here.

	bytes := []byte("\nAnother Text from main.go") //can prepare a byte and through this can also write into the file

	createdFile.Write(bytes) // use only write method for working with bytes and not writestring.

	// Read and write to another file in streaming fashion

	sourceFile, err := os.Open("example.txt")

	if err != nil {

		fmt.Println("Getting Error In Reading Source file", err)
		panic(err)
	}

	defer sourceFile.Close()

	targetFile, err := os.Create("targetFile.txt")

	if err != nil {

		fmt.Println("Getting Error In Creating Target file", err)
		panic(err)
	}

	defer targetFile.Close()

	reader := bufio.NewReader(sourceFile)

	writer := bufio.NewWriter(targetFile)

	for {

		readByte, err := reader.ReadByte()

		if err != nil {

			if err.Error() != "EOF" {

				fmt.Println("Getting Error In Adding Data into target file", err)
				panic(err)

			}

			break

		}

		e := writer.WriteByte(readByte)

		if e != nil {

			fmt.Println("Getting Error In Creating Target file", err)
			panic(e)
		}

	}

	writer.Flush()

	fmt.Println("Finished Writing To New File.")

	//DELETE A File.

	erro := os.Remove("example2.txt")

	if erro != nil {

		fmt.Println("Getting Error In Creating Target file", erro)
		panic(erro)
	}

}
