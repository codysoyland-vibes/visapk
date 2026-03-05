package render

import (
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"strings"
)

// X509Renderer renders PEM-encoded certificates and keys.
// Adapted from dagdotdev's internal/apk/x509.go.
type X509Renderer struct{}

func (r *X509Renderer) Render(content []byte, width int) string {
	var b strings.Builder

	block, rest := pem.Decode(content)
	for block != nil {
		switch block.Type {
		case "CERTIFICATE":
			renderCert(&b, block.Bytes)
		case "RSA PUBLIC KEY", "PUBLIC KEY":
			renderPublicKey(&b, block.Bytes)
		default:
			fmt.Fprintf(&b, "--- %s ---\n", block.Type)
			fmt.Fprintf(&b, "(%d bytes)\n\n", len(block.Bytes))
		}
		if len(rest) == 0 {
			break
		}
		block, rest = pem.Decode(rest)
	}

	if b.Len() == 0 {
		// Try parsing as DER directly.
		renderCert(&b, content)
	}

	if b.Len() == 0 {
		return "Unable to parse certificate/key data"
	}

	return b.String()
}

func (r *X509Renderer) Name() string {
	return "x509"
}

func renderCert(b *strings.Builder, der []byte) {
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		fmt.Fprintf(b, "Error parsing certificate: %v\n", err)
		return
	}

	fmt.Fprintf(b, "Certificate:\n")
	fmt.Fprintf(b, "    Data:\n")
	fmt.Fprintf(b, "        Version: %d (0x%x)\n", cert.Version, cert.Version-1)
	fmt.Fprintf(b, "        Serial Number: %s\n", cert.SerialNumber.String())
	fmt.Fprintf(b, "        Signature Algorithm: %s\n", algName(cert.SignatureAlgorithm.String()))
	fmt.Fprintf(b, "        Issuer: %s\n", formatPKIXName(cert.Issuer))
	fmt.Fprintf(b, "        Validity\n")
	fmt.Fprintf(b, "            Not Before: %s\n", cert.NotBefore.Format("Jan _2 15:04:05 2006 GMT"))
	fmt.Fprintf(b, "            Not After : %s\n", cert.NotAfter.Format("Jan _2 15:04:05 2006 GMT"))
	fmt.Fprintf(b, "        Subject: %s\n", formatPKIXName(cert.Subject))
	fmt.Fprintf(b, "        Subject Public Key Info:\n")
	fmt.Fprintf(b, "            Public Key Algorithm: %s\n", algName(cert.PublicKeyAlgorithm.String()))

	switch p := cert.PublicKey.(type) {
	case *ecdsa.PublicKey:
		fmt.Fprintf(b, "                Public-Key: (%d bit)\n", p.Params().BitSize)
		fmt.Fprintf(b, "                NIST CURVE: %s\n", p.Params().Name)
	case *rsa.PublicKey:
		fmt.Fprintf(b, "                Public-Key: (%d bit)\n", p.N.BitLen())
		fmt.Fprintf(b, "                Exponent: %d (%#x)\n", p.E, p.E)
	}

	if cert.IsCA {
		fmt.Fprintf(b, "        X509v3 Basic Constraints: critical\n")
		fmt.Fprintf(b, "            CA:TRUE\n")
	}

	if len(cert.DNSNames) > 0 {
		fmt.Fprintf(b, "        X509v3 Subject Alternative Name:\n")
		fmt.Fprintf(b, "            DNS: %s\n", strings.Join(cert.DNSNames, ", "))
	}

	if len(cert.EmailAddresses) > 0 {
		fmt.Fprintf(b, "        Email Addresses:\n")
		for _, email := range cert.EmailAddresses {
			fmt.Fprintf(b, "            %s\n", email)
		}
	}

	if cert.KeyUsage != 0 {
		fmt.Fprintf(b, "        X509v3 Key Usage:\n")
		fmt.Fprintf(b, "            %s\n", formatKeyUsage(cert.KeyUsage))
	}

	fmt.Fprintf(b, "    Signature Algorithm: %s\n", algName(cert.SignatureAlgorithm.String()))
	fmt.Fprintf(b, "    Signature Value:\n        ")
	for i, sb := range cert.Signature {
		if i > 0 && i%18 == 0 {
			fmt.Fprintf(b, "\n        ")
		}
		fmt.Fprintf(b, "%02x", sb)
		if i < len(cert.Signature)-1 {
			b.WriteByte(':')
		}
	}
	fmt.Fprintf(b, "\n\n")
}

func renderPublicKey(b *strings.Builder, der []byte) {
	pub, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		fmt.Fprintf(b, "Error parsing public key: %v\n", err)
		return
	}

	switch p := pub.(type) {
	case *rsa.PublicKey:
		fmt.Fprintf(b, "RSA Public-Key: (%d bit)\n", p.N.BitLen())
		fmt.Fprintf(b, "Exponent: %d (%#x)\n", p.E, p.E)
	case *ecdsa.PublicKey:
		fmt.Fprintf(b, "ECDSA Public-Key: (%d bit)\n", p.Params().BitSize)
		fmt.Fprintf(b, "NIST CURVE: %s\n", p.Params().Name)
	default:
		fmt.Fprintf(b, "Public Key: %T\n", pub)
	}
	fmt.Fprintf(b, "\n")
}

func algName(in string) string {
	switch in {
	case "SHA256-RSA":
		return "sha256WithRSAEncryption"
	case "SHA384-RSA":
		return "sha384WithRSAEncryption"
	case "SHA512-RSA":
		return "sha512WithRSAEncryption"
	case "ECDSAWithP256AndSHA256", "ECDSA-SHA256":
		return "ecdsa-with-SHA256"
	case "ECDSAWithP384AndSHA384", "ECDSA-SHA384":
		return "ecdsa-with-SHA384"
	case "RSA":
		return "rsaEncryption"
	case "ECDSA":
		return "id-ecPublicKey"
	}
	return in
}

func formatPKIXName(name pkix.Name) string {
	s := name.String()
	chunks := strings.Split(s, ",")
	for i, j := 0, len(chunks)-1; i < j; i, j = i+1, j-1 {
		chunks[i], chunks[j] = chunks[j], chunks[i]
	}
	for i, chunk := range chunks {
		chunks[i] = strings.Join(strings.Split(chunk, "="), " = ")
	}
	return strings.Join(chunks, ", ")
}

func formatKeyUsage(ku x509.KeyUsage) string {
	var usages []string
	pairs := []struct {
		flag x509.KeyUsage
		name string
	}{
		{x509.KeyUsageDigitalSignature, "Digital Signature"},
		{x509.KeyUsageContentCommitment, "Content Commitment"},
		{x509.KeyUsageKeyEncipherment, "Key Encipherment"},
		{x509.KeyUsageDataEncipherment, "Data Encipherment"},
		{x509.KeyUsageKeyAgreement, "Key Agreement"},
		{x509.KeyUsageCertSign, "Certificate Sign"},
		{x509.KeyUsageCRLSign, "CRL Sign"},
	}
	for _, p := range pairs {
		if ku&p.flag != 0 {
			usages = append(usages, p.name)
		}
	}
	if len(usages) == 0 {
		return "None"
	}
	return strings.Join(usages, ", ")
}
