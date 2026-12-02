package git

import "github.com/rootmyself/dcraft/internal/i18n"

// scriptMessages is the token table the renderer substitutes into the reviewed
// script body. Every token resolves in the language the script is generated in;
// the script itself never reads DCRAFT_LANG, so its output cannot change when
// it runs on a server or in CI.
func scriptMessages(c *i18n.Catalog) []string {
	return []string{
		"{{DIE_PREFIX}}", i18n.Resolve(c, msgDiePrefix),
		"{{HEADER}}", i18n.Resolve(c, msgHeader),
		"{{DIE_1}}", i18n.Resolve(c, msgDie1),
		"{{DIE_2}}", i18n.Resolve(c, msgDie2),
		"{{DIE_3}}", i18n.Resolve(c, msgDie3),
		"{{DIE_4}}", i18n.Resolve(c, msgDie4),
		"{{DIE_5}}", i18n.Resolve(c, msgDie5),
		"{{DIE_6}}", i18n.Resolve(c, msgDie6),
		"{{DIE_7}}", i18n.Resolve(c, msgDie7),
		"{{DIE_8}}", i18n.Resolve(c, msgDie8),
		"{{DIE_9}}", i18n.Resolve(c, msgDie9),
		"{{DIE_10}}", i18n.Resolve(c, msgDie10),
		"{{DIE_11}}", i18n.Resolve(c, msgDie11),
		"{{DIE_12}}", i18n.Resolve(c, msgDie12),
		"{{DIE_13}}", i18n.Resolve(c, msgDie13),
		"{{DIE_14}}", i18n.Resolve(c, msgDie14),
		"{{DIE_15}}", i18n.Resolve(c, msgDie15),
		"{{DIE_16}}", i18n.Resolve(c, msgDie16),
		"{{DIE_17}}", i18n.Resolve(c, msgDie17),
		"{{DIE_18}}", i18n.Resolve(c, msgDie18),
		"{{DIE_19}}", i18n.Resolve(c, msgDie19),
		"{{DIE_20}}", i18n.Resolve(c, msgDie20),
		"{{DIE_21}}", i18n.Resolve(c, msgDie21),
		"{{DIE_22}}", i18n.Resolve(c, msgDie22),
		"{{DIE_23}}", i18n.Resolve(c, msgDie23),
		"{{DIE_24}}", i18n.Resolve(c, msgDie24),
		"{{DIE_25}}", i18n.Resolve(c, msgDie25),
		"{{DIE_26}}", i18n.Resolve(c, msgDie26),
		"{{DIE_27}}", i18n.Resolve(c, msgDie27),
		"{{DIE_28}}", i18n.Resolve(c, msgDie28),
		"{{DIE_29}}", i18n.Resolve(c, msgDie29),
		"{{DIE_30}}", i18n.Resolve(c, msgDie30),
		"{{DIE_31}}", i18n.Resolve(c, msgDie31),
		"{{DIE_32}}", i18n.Resolve(c, msgDie32),
		"{{DIE_33}}", i18n.Resolve(c, msgDie33),
		"{{DIE_34}}", i18n.Resolve(c, msgDie34),
		"{{DIE_35}}", i18n.Resolve(c, msgDie35),
		"{{DIE_36}}", i18n.Resolve(c, msgDie36),
		"{{DIE_37}}", i18n.Resolve(c, msgDie37),
		"{{DIE_38}}", i18n.Resolve(c, msgDie38),
		"{{SAY_1}}", i18n.Resolve(c, msgSay1),
		"{{DIE_39}}", i18n.Resolve(c, msgDie39),
		"{{SAY_2}}", i18n.Resolve(c, msgSay2),
		"{{SAY_3}}", i18n.Resolve(c, msgSay3),
		"{{SAY_4}}", i18n.Resolve(c, msgSay4),
		"{{SAY_5}}", i18n.Resolve(c, msgSay5),
	}
}
