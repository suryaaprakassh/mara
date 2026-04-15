package main

import (
	"fmt"
	"log"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/spf13/cobra"
)

var store = NewKeyStore()
var secret = NewSecret(store)

var rootCmd = &cobra.Command{
	Use:   "mara [key]",
	Short: "Generate code for given key",
	Args:  cobra.ExactArgs(1),
	Run:   GetKey,
}

var writeCmd = &cobra.Command{
	Use:   "write [key] [value]",
	Short: "Write a key to the generator",
	Args:  cobra.ExactArgs(2),
	Run:   WriteKey,
}

var deleteCmd = &cobra.Command{
	Use:   "delete [key]",
	Short: "Delete the given key",
	Args:  cobra.ExactArgs(1),
	Run:   DeleteKey,
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "list all the keys",
	Args:  cobra.NoArgs,
	Run:   ListKeys,
}

func ListKeys(cmd *cobra.Command, args []string) {
	keys := secret.store.ReadKeys()
	for _, k := range keys {
		fmt.Println(k)
	}
}

func GetKey(cmd *cobra.Command, args []string) {
	key := args[0]
	code, err := secret.ReadSecure(key)
	if err != nil {
		log.Fatal(err.Error())
	}
	currentCode, err := totp.GenerateCode(code, time.Now())
	if err != nil {
		log.Fatal(err.Error())
	}
	CopytoClipboardMac(currentCode)
}

func WriteKey(cmd *cobra.Command, args []string) {
	key := args[0]
	val := args[1]
	_, err := totp.GenerateCode(val, time.Now())
	if err != nil {
		log.Fatal("Not a valid key!", err.Error())
	}
	err = secret.WriteSecure(key, val)
	if err != nil {
		log.Fatal(err.Error())
	}
}

func DeleteKey(cmd *cobra.Command, args []string) {
	key := args[0]
	err := secret.DeleteSecure(key)
	if err != nil {
		log.Fatal(err.Error())
	}
}

func init() {
	rootCmd.AddCommand(listCmd, writeCmd, deleteCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err.Error())
	}
}
