package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// convertCodePoint はコードポイント文字列を文字に変換する関数
func convertCodePoint(codePointStr string) (string, error) {
	parts := strings.Split(codePointStr, "_")
	var runes []rune

	for _, part := range parts {
		code, err := strconv.ParseUint(part, 16, 64)
		if err != nil {
			return "", fmt.Errorf("16進数文字列のパースに失敗しました: %v", err)
		}
		runes = append(runes, rune(code))
	}

	return string(runes), nil
}

func main() {
	// --- コマンドライン引数の設定 ---
	// -in と -out のフラグを定義。デフォルト値も設定
	inputFilePath := flag.String("in", "input.txt", "入力ファイルのパス")
	outputFilePath := flag.String("out", "output.txt", "出力ファイルのパス")

	// コマンドライン引数をパース
	flag.Parse()

	// 入力ファイルを開く
	inFile, err := os.Open(*inputFilePath)
	if err != nil {
		fmt.Printf("入力ファイル '%s' を開けませんでした :%v\n", *inputFilePath, err)
		return
	}
	defer inFile.Close()

	// 出力ファイルを作成（既に存在する場合は上書き）
	outFile, err := os.Create(*outputFilePath)
	if err != nil {
		fmt.Printf("出力ファイル '%s' を作成できませんでした: %v\n", *outputFilePath, err)
		return
	}
	defer outFile.Close()

	// ファイルを1行ずつ読み込むためのスキャナ
	scanner := bufio.NewScanner(inFile)
	writer := bufio.NewWriter(outFile)

	// 各行をスキャンして処理
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue // 空行はスキップ
		}

		// コードポイントを文字に変換
		convertedChar, err := convertCodePoint(line)
		if err != nil {
			fmt.Printf("行の処理中にエラーが発生しました (%s) : %v\n", line, err)
			continue
		}

		// 変換結果を出力ファイルに書き込む
		_, err = writer.WriteString(line + "\t" + convertedChar + "\n")
		if err != nil {
			fmt.Println("出力ファイルへの書き込みに失敗しました", err)
			return
		}

		// スキャナにエラーがないか確認
		if err := scanner.Err(); err != nil {
			fmt.Printf("ファイルの読み込み中にエラーが発生しました:", err)
			return
		}

		// バッファに溜まったデータをファイルに書き出す
		writer.Flush()

		fmt.Printf("処理が完了しました。結果は '%s' に出力されました。\n", *outputFilePath)
	}
}
