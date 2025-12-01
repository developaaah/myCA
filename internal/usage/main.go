package usage

import (
	"fmt"

	"github.com/fatih/color"
	"gitlab.com/developaaah/myca/internal/config"
)

var Message = map[string]string{
	"ca":       "Create a new CA",
	"ca_dir":   "Path to CA directory (default: " + config.Paths["ca"] + ")",
	"ca_cn":    "Common Name of CA (default: \"Internal Root CA\")",
	"ca_org":   "Organisation of the CA (default: \"Internal PKI\")",
	"ca_days":  "Validity of CA certificate (default: 3650)",
	"ca_force": "Force recreation of CA",

	"cert":              "Create or renew a certificate",
	"cert_ca_dir":       "Path to CA directory (default: " + config.Paths["ca"] + ")",
	"cert_cn":           "(required) Common Name of certificate (e.g. \"nomad-server-1.internal\")",
	"cert_dns":          "Comma-separated list of DNS SANs (e.g. \"nomad-server-1.internal,nomad.service\")",
	"cert_ip":           "Comma-separated list of IP SANs (e.g. \"10.0.0.1,10.0.0.2\")",
	"cert_dir":          "Directory to write cert/key pair to (default: " + config.Paths["certs"] + ")",
	"cert_cert_out":     "Path to write certificate to (PEM)",
	"cert_key_out":      "Path to write private key to (PEM)",
	"cert_days":         "Validity of certificate (default: 365)",
	"cert_renew_before": "Number of days before certificate expiry to renew (default: 30)",
	"cert_p12":          "Create a PKCS#12 (.p12) bundle",
	"cert_p12_pass":     "Password for PKCS#12 (.p12) bundle (default: \"\")",
}

func Header() {
	blue := color.New(color.FgBlue)
	blue.Add(color.Bold).Print("myCA ")
	fmt.Println("- Internal PKI Tool")
}

func Usage() {

	green := color.New(color.FgGreen)
	yellow := color.New(color.FgYellow)
	gray := color.RGB(128, 128, 128).Add(color.Italic)

	fmt.Println(" ")
	green.Println("usage:")
	fmt.Print("  myca ca   [flags]    ")
	gray.Println(Message["ca"])
	fmt.Print("  myca cert [flags]    ")
	gray.Println(Message["cert"])

	fmt.Println("\n")

	yellow.Println("Commands:")
	fmt.Print("  myca ca ")
	gray.Println("[flags]")
	fmt.Print("    -dir     ")
	gray.Println(Message["ca_dir"])
	fmt.Print("    -cn      ")
	gray.Println(Message["ca_cn"])
	fmt.Print("    -org     ")
	gray.Println(Message["ca_org"])
	fmt.Print("    -days    ")
	gray.Println(Message["ca_days"])
	fmt.Print("    -force   ")
	gray.Println(Message["ca_force"])

	fmt.Println("")
	fmt.Print("  myca cert ")
	gray.Println("[flags]")
	fmt.Print("    -ca-dir         ")
	gray.Println(Message["cert_ca_dir"])
	fmt.Print("    -cn             ")
	gray.Println(Message["cert_cn"])
	fmt.Print("    -dns            ")
	gray.Println(Message["cert_dns"])
	fmt.Print("    -ip             ")
	gray.Println(Message["cert_ip"])
	fmt.Print("    -dir            ")
	gray.Println(Message["cert_dir"])
	fmt.Print("    -cert-out       ")
	gray.Println(Message["cert_cert_out"])
	fmt.Print("    -key-out        ")
	gray.Println(Message["cert_key_out"])
	fmt.Print("    -days           ")
	gray.Println(Message["cert_days"])
	fmt.Print("    -renew-before   ")
	gray.Println(Message["cert_renew_before"])
	fmt.Print("    -p12            ")
	gray.Println(Message["cert_p12"])
	fmt.Print("    -p12-pass       ")
	gray.Println(Message["cert_p12_pass"])

	color.Unset()
}
