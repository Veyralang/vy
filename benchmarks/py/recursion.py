import sys

def fib(n):
    if n <= 1:
        return n
    return fib(n - 1) + fib(n - 2)

def main():
    n = int(sys.argv[1]) if len(sys.argv) > 1 else 38
    print(fib(n))

if __name__ == "__main__":
    main()
