import colony

GROUND = {"lichen": "ice", "crystal": "regolith"}

correct = attempted = 0
for i, question in enumerate(colony.exam()):
    if not question.choices:
        continue
    attempted += 1
    ground = GROUND.get(question.prompt, "soil")
    if ground in question.choices and colony.answer(i, question.choices.index(ground)):
        correct += 1
colony.report(correct * 100 // attempted if attempted else 0)
