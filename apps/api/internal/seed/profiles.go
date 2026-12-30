package seed

type countryProfile struct {
	code             string
	currencyCode     string
	minorUnitDigits  int
	headcountShare   float64
	salaryMultiplier float64
	unitsPerUSD      float64
	roundTo          float64
	femaleNames      []string
	maleNames        []string
	lastNames        []string
}

type departmentProfile struct {
	id               int16
	headcountShare   float64
	salaryMultiplier float64
	jobTitle         string
	functionName     string
}

type levelProfile struct {
	id             int16
	headcountShare float64
	baseSalaryUSD  float64
	titlePrefix    string
	leadsFunction  bool
}

var countryProfiles = []countryProfile{
	{"US", "USD", 2, 0.28, 1.00, 1, 500,
		[]string{"Emma", "Olivia", "Ava", "Sophia", "Madison", "Grace", "Hannah", "Natalie"},
		[]string{"Liam", "Noah", "Mason", "Ethan", "Lucas", "Henry", "Caleb", "Owen"},
		[]string{"Smith", "Johnson", "Williams", "Garcia", "Miller", "Davis", "Martinez", "Wilson", "Anderson", "Taylor"}},
	{"IN", "INR", 2, 0.26, 0.32, 83.3, 10000,
		[]string{"Aditi", "Priya", "Ananya", "Kavya", "Meera", "Divya", "Sneha", "Ishita"},
		[]string{"Arjun", "Rahul", "Vikram", "Karthik", "Rohan", "Aditya", "Nikhil", "Sanjay"},
		[]string{"Sharma", "Patel", "Iyer", "Reddy", "Nair", "Gupta", "Singh", "Rao", "Menon", "Kulkarni"}},
	{"GB", "GBP", 2, 0.11, 0.78, 0.787, 250,
		[]string{"Amelia", "Isla", "Poppy", "Freya", "Charlotte", "Eleanor", "Imogen", "Lucy"},
		[]string{"Oliver", "George", "Harry", "Jack", "Alfie", "Thomas", "Edward", "James"},
		[]string{"Jones", "Brown", "Evans", "Walker", "Wright", "Hughes", "Green", "Clarke", "Hall", "Wood"}},
	{"DE", "EUR", 2, 0.09, 0.80, 0.926, 250,
		[]string{"Mia", "Lena", "Hannah", "Clara", "Johanna", "Marie", "Greta", "Frieda"},
		[]string{"Lukas", "Felix", "Jonas", "Maximilian", "Paul", "Moritz", "Finn", "Emil"},
		[]string{"Schneider", "Fischer", "Weber", "Becker", "Hoffmann", "Schulz", "Koch", "Richter", "Klein", "Wolf"}},
	{"CA", "CAD", 2, 0.07, 0.82, 1.37, 500,
		[]string{"Chloe", "Zoe", "Maya", "Claire", "Abigail", "Leah", "Nora", "Audrey"},
		[]string{"William", "Benjamin", "Logan", "Nathan", "Samuel", "Gabriel", "Adam", "Connor"},
		[]string{"Tremblay", "Roy", "Campbell", "Macdonald", "Gagnon", "Stewart", "Fraser", "Morrison", "Chan", "Bouchard"}},
	{"FR", "EUR", 2, 0.05, 0.72, 0.926, 250,
		[]string{"Camille", "Manon", "Louise", "Juliette", "Chloe", "Alice", "Jeanne", "Margaux"},
		[]string{"Louis", "Hugo", "Arthur", "Jules", "Antoine", "Mathis", "Theo", "Bastien"},
		[]string{"Martin", "Bernard", "Dubois", "Laurent", "Moreau", "Lefebvre", "Girard", "Rousseau", "Fontaine", "Mercier"}},
	{"AU", "AUD", 2, 0.05, 0.85, 1.52, 500,
		[]string{"Matilda", "Ruby", "Willow", "Sienna", "Evie", "Georgia", "Harper", "Tahlia"},
		[]string{"Cooper", "Lachlan", "Hamish", "Archie", "Riley", "Angus", "Darcy", "Hudson"},
		[]string{"Thompson", "White", "Harris", "Kelly", "Ryan", "Robinson", "Mitchell", "Murphy", "Nguyen", "King"}},
	{"SG", "SGD", 2, 0.04, 0.88, 1.35, 500,
		[]string{"Hui Min", "Jia Yi", "Xin Yi", "Siti", "Mei Ling", "Rachel", "Nurul", "Shu Ting"},
		[]string{"Wei Jie", "Jun Hao", "Zhi Wei", "Farhan", "Kai Wen", "Daniel", "Hafiz", "Yong Sheng"},
		[]string{"Tan", "Lim", "Lee", "Ng", "Ong", "Wong", "Goh", "Chua", "Teo", "Koh"}},
	{"BR", "BRL", 2, 0.03, 0.38, 5.55, 1000,
		[]string{"Ana", "Beatriz", "Larissa", "Fernanda", "Juliana", "Mariana", "Leticia", "Camila"},
		[]string{"Joao", "Pedro", "Gustavo", "Rafael", "Thiago", "Bruno", "Felipe", "Mateus"},
		[]string{"Silva", "Santos", "Oliveira", "Souza", "Pereira", "Costa", "Almeida", "Ribeiro", "Carvalho", "Barbosa"}},
	{"JP", "JPY", 0, 0.02, 0.65, 149, 10000,
		[]string{"Yui", "Sakura", "Aoi", "Hina", "Misaki", "Rin", "Ayaka", "Haruka"},
		[]string{"Haruto", "Ren", "Yuto", "Sota", "Daiki", "Kenta", "Takumi", "Hiroshi"},
		[]string{"Sato", "Suzuki", "Takahashi", "Tanaka", "Watanabe", "Ito", "Yamamoto", "Nakamura", "Kobayashi", "Kato"}},
}

var departmentProfiles = []departmentProfile{
	{1, 0.32, 1.18, "Software Engineer", "Engineering"},
	{2, 0.07, 1.15, "Product Manager", "Product"},
	{3, 0.05, 1.02, "Product Designer", "Design"},
	{4, 0.16, 1.00, "Account Executive", "Sales"},
	{5, 0.07, 0.94, "Marketing Specialist", "Marketing"},
	{6, 0.14, 0.72, "Support Specialist", "Customer Support"},
	{7, 0.05, 1.00, "Financial Analyst", "Finance"},
	{8, 0.04, 0.90, "People Partner", "People"},
	{9, 0.07, 0.86, "Operations Analyst", "Operations"},
	{10, 0.03, 1.20, "Legal Counsel", "Legal"},
}

var levelProfiles = []levelProfile{
	{1, 0.24, 62000, "Associate ", false},
	{2, 0.31, 84000, "", false},
	{3, 0.23, 112000, "Senior ", false},
	{4, 0.12, 141000, "Lead ", false},
	{5, 0.065, 165000, "Manager, ", true},
	{6, 0.028, 214000, "Director of ", true},
	{7, 0.007, 292000, "VP of ", true},
}
