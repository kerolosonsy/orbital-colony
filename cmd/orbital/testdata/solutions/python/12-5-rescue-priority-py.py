import heapq

import colony


def push(q, request):
    heapq.heappush(q, (-request.priority, request.id))  # highest priority, then lowest id


def main():
    q = []
    for request in colony.rescue_arrivals():
        push(q, request)
    served = 0
    while q:
        _, id = heapq.heappop(q)
        if not colony.rescue(id):
            return
        served += 1
        for request in colony.rescue_arrivals():
            push(q, request)
    colony.report(served)


main()
