package game

// The brute is the tallest and broadest kind. It keeps the original walking
// animation, while ordinary moortuzicks use a separate zombie arm/head pose.
const (
	bruteSpawnChanceStartPercent = 5
	bruteSpawnChanceFinalPercent = 30
	bruteSpeedMultiplier         = 0.5
	bruteHeightMultiplier        = 1.2
	bruteBodyWidthMultiplier     = 2.0
	bruteLimbWidthMultiplier     = 1.7
	bruteHeadSizeMultiplier      = 1.2
	bruteShoulderSpread          = 5.0
	bruteBellyRadius             = 11.0
	bruteBellyPosition           = 0.35 // Fraction of the hip-to-shoulder distance.
	bruteHalfWidth               = 32.0 // Includes the broad body and swinging arms.

	// Nominal height at scale 1, including the head and feet, without gait bob.
	bruteStandingHeight = (moortuzickHipHeight+moortuzickTorsoLength+moortuzickNeckLength+moortuzickHeadOffset)*bruteHeightMultiplier +
		moortuzickHeadRadius*bruteHeadSizeMultiplier + moortuzickFootWidth*bruteLimbWidthMultiplier/2

	bruteBaseDamage             = 210
	bruteDamageVariationPercent = 10
	bruteMinDamage              = bruteBaseDamage - bruteBaseDamage*bruteDamageVariationPercent/100
	bruteMaxDamage              = bruteBaseDamage + bruteBaseDamage*bruteDamageVariationPercent/100

	bruteBaseHealth             = 750
	bruteHealthVariationPercent = 10
	bruteMinHealth              = bruteBaseHealth - bruteBaseHealth*bruteHealthVariationPercent/100
	bruteMaxHealth              = bruteBaseHealth + bruteBaseHealth*bruteHealthVariationPercent/100
)
