import sys

def main():
    n = int(sys.argv[1]) if len(sys.argv) > 1 else 100000000
    total = 0
    for i in range(n):
        total += i
    print(total)

if __name__ == "__main__":
    main()
