package questions

// categoryDomain maps source categories to CCNA blueprint domains.
var categoryDomain = map[string]string{
	// Z-eq categories
	"Network Fundamentals":           "Network Fundamentals",
	"Network Fundamentals & Tools":   "Network Fundamentals",
	"OSI Model":                      "Network Fundamentals",
	"TCP/IP/DNS Protocols":           "Network Fundamentals",
	"IP Addressing IPv4/IPv6":        "Network Fundamentals",
	"IP Addressing IPv4/Ipv6":        "Network Fundamentals",
	"Network Access":                 "Network Access",
	"Switching & VLAN":               "Network Access",
	"Wireless":                       "Network Access",
	"Wireless LANs":                  "Network Access",
	"Routing & Protocols":            "IP Connectivity",
	"WAN & SDN/Virtualization":       "IP Services",
	"Security AAA & ACL":             "Security Fundamentals",
	"Security Operations":            "Security Fundamentals",
	"Automation & DevOps":            "Automation and Programmability",
	"Automation and AI":              "Automation and Programmability",
	"AI & Machine Learning":          "Automation and Programmability",
	// Hugging Face categories
	"Networking Fundamentals":        "Network Fundamentals",
	"Network Architecture":           "Network Fundamentals",
	"IPv4 Addressing":                "Network Fundamentals",
	"IPv6":                           "Network Fundamentals",
	"Ethernet LANs":                  "Network Access",
	"VLANs and STP":                  "Network Access",
	"IPv4 Routing":                   "IP Connectivity",
	"OSPF":                           "IP Connectivity",
	"IP Services":                    "IP Services",
	"IP Access Control Lists":        "Security Fundamentals",
	"Security Services":              "Security Fundamentals",
	"Network Automation":             "Automation and Programmability",
	// Subnetting
	"Subnetting": "Subnetting",
	"Subnetting & VLSM": "Subnetting",
	"CIDR & Supernetting": "Subnetting",
	"IP Subnet Calculation": "Subnetting",
}

func mapDomain(category string) string {
	if d, ok := categoryDomain[category]; ok {
		return d
	}
	return "Network Fundamentals"
}
