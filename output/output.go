package output

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/common-nighthawk/go-figure"
	"github.com/fatih/color"
)

const separatorCount = 55

var urlRegex = regexp.MustCompile(`^(https?:\/\/)?([a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}(:[0-9]{1,5})?(\/.*)?$`)

var (
	neutral = color.New(color.Bold, color.FgWhite).PrintlnFunc()
	info    = color.New(color.Bold, color.FgBlue).PrintlnFunc()
	warning = color.New(color.Bold, color.FgYellow).PrintlnFunc()
	error   = color.New(color.Bold, color.FgRed).PrintlnFunc()
)

func PrintBanner(productName string, productVersion string) {
	fmt.Println(strings.Repeat("*", separatorCount))

	aquila := figure.NewColorFigure(productName, "epic", "red", true)
	aquila.Print()

	fmt.Println()
	printNeutral("    Web Application Reconnaissance From Above")
	printNeutral("\t  github.com/abdul-razaq/aquila")
	printNeutral("\t\tVersion " + productVersion)
	fmt.Println()

	printWarning("    ⚠️  " + "This tool is for Authorized testing ONLY.\n\t  Unauthorized testing is illegal.")
	fmt.Println()

	fmt.Println(strings.Repeat("*", separatorCount))
}

func PrintDisclaimer() {
	fmt.Println()
	printError("\t      ⚠️  LEGAL DISCLAIMER\n")

	printWarning("This tool is for authorized security testing ONLY")
	fmt.Println(strings.Repeat("=", separatorCount))
	fmt.Println()

	printNeutral("● Unauthorized access to systems is ILLEGAL.\n")
	printNeutral("● Only scan systems you own or have explicit permission to test.\n")
	printNeutral("● By using this tool, you acknowledge that you are responsible.\n")
	printNeutral("● The author is not liable for any misuse of this tool.\n")
}

func RequireUserAcceptance() {
	fmt.Println()
	printWarning("By typing \"yes\" you confirm that you have read and accepted the above disclaimer.\n")

	var input string
	fmt.Scanln(&input)

	if strings.ToLower(strings.Trim(input, " ")) != "yes" {
		printError("You have not accepted the disclaimer. Exiting...")
		return
	}
}

func CollectURL(input *string) {
	fmt.Println()
	printInfo("Enter the target URL to scan: ")

	fmt.Scanln(input)

	validURL := urlRegex.MatchString(*input)
	if !validURL {
		printError("Invalid URL. Please enter a valid URL.")
		CollectURL(input)
	}
}

func printInfo(value string) {
	info(value)
}

func printWarning(value string) {
	warning(value)
}

func printError(value string) {
	error(value)
}

func printNeutral(value string) {
	neutral(value)
}
