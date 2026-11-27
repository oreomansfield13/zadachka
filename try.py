digits = "9876543210"
choices = ["+","-",""]
solutions = []

def generate(pos, expr):
    if pos == len(digits) - 1:
        if eval(expr) == 200:
            solutions.append(expr + " = 200")
        return
    for op in choices:
        generate(pos + 1, expr + op + digits[pos + 1])

generate(0, digits[0])

for s in solutions:
    print(s)

print("Решений:", len(solutions))