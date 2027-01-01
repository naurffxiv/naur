package ffxiv

type Job int

const (
	GNB Job = iota
	PLD
	GLD
	DRK
	WAR
	MRD
	SCH
	ACN // Arcanist
	SGE
	AST
	WHM
	CNJ
	SAM
	DRG
	NIN
	MNK
	RPR
	VPR
	BRD
	MCH
	DNC
	BLM
	BLU
	SMN
	PCT
	RDM
	LNC
	PUG
	ROG
	THM
	ARC // Archer
	Unknown
)

func JobFromAbbreviation(abbreviation string) Job {
	switch abbreviation {
	case "GNB":
		return GNB
	case "PLD":
		return PLD
	case "GLD":
		return GLD
	case "DRK":
		return DRK
	case "WAR":
		return WAR
	case "MRD":
		return MRD
	case "SCH":
		return SCH
	case "ACN":
		return ACN
	case "SGE":
		return SGE
	case "AST":
		return AST
	case "WHM":
		return WHM
	case "CNJ":
		return CNJ
	case "SAM":
		return SAM
	case "DRG":
		return DRG
	case "NIN":
		return NIN
	case "MNK":
		return MNK
	case "RPR":
		return RPR
	case "VPR":
		return VPR
	case "BRD":
		return BRD
	case "MCH":
		return MCH
	case "DNC":
		return DNC
	case "BLM":
		return BLM
	case "BLU":
		return BLU
	case "SMN":
		return SMN
	case "PCT":
		return PCT
	case "RDM":
		return RDM
	case "LNC":
		return LNC
	case "PUG":
		return PUG
	case "ROG":
		return ROG
	case "THM":
		return THM
	case "ARC":
		return ARC
	}
	return Unknown
}

func (j Job) Emoji() string {
	switch j {
	case GNB:
		return "<:GBR:1576489128449675294>"
	case PLD:
		return "<:PLD:1576489140596248588>"
	case GLD:
		return "<:gld:1576489169776283758>"
	case DRK:
		return "<:DRK:1576489124439793805>"
	case WAR:
		return "<:WAR:1576489157276991719>"
	case MRD:
		return "<:mrd:1576489179750203454>"
	case SCH:
		return "<:SCH:1576489149186441356>"
	case ACN:
		return "<:acn:1576489161270100039>"
	case SGE:
		return "<:SGE:1576489151610753046>"
	case AST:
		return "<:AST:1576489110510510102>"
	case WHM:
		return "<:WHM:1576489159197990922>"
	case CNJ:
		return "<:cnj:1576489165888036984>"
	case SAM:
		return "<:SAM:1576489147105943663>"
	case DRG:
		return "<:DRG:1576489122615525567>"
	case NIN:
		return "<:NIN:1576489133944086561>"
	case MNK:
		return "<:MNK:1576489132254040124>"
	case RPR:
		return "<:RPR:1576489145260441660>"
	case VPR:
		return "<:VPR:1576489155012337830>"
	case BRD:
		return "<:BRD:1576489118479687900>"
	case MCH:
		return "<:MCH:1576489130324656188>"
	case DNC:
		return "<:DNC:1576489120694411305>"
	case BLM:
		return "<:BLM:1576489114721714397>"
	case BLU:
		return "<:BLU:1576489116487647372>"
	case SMN:
		return "<:SMN:1576489153548525598>"
	case RDM:
		return "<:RDM:1576489143561756682>"
	case PCT:
		return "<:PCT:1576489138650349648>"
	case LNC:
		return "<:lnc:1576489177556590592>"
	case PUG:
		return "<:pgl:1576489181583253547>"
	case ROG:
		return "<:rog:1576489183764291644>"
	case THM:
		return "<:thm:1576489195558412451>"
	case ARC:
		return "<:arc:1576489163295825963>"
	}
	return "<:FSH:1576489126595665970>"
}
