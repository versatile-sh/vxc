package bidichk

var A = "a‭b" // want "found dangerous unicode character sequence LEFT-TO-RIGHT-OVERRIDE"

var B = "a⁧b" // want "found dangerous unicode character sequence RIGHT-TO-LEFT-ISOLATE"
