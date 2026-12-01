fun String.countVowels(): Int {
    return this.count ({ it.lowercaseChar() in "aeiou" })
}
fun Int.isEven(): Boolean {
    return this % 2 == 0
}
fun safeLength(text: String?): Int {
    return text?.length ?: 0
}
fun main() {
    println("Vowels count: ${"Kotlin Programming".countVowels()}")
    println("Is 10 even? ${10.isEven()}")
    println("Is 7 even? ${7.isEven()}")
    println("Length of 'Hello': ${safeLength("Hello")}")
    println("Length of null: ${safeLength(null)}")
}
