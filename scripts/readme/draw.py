import architecture
import hero
import upload

if __name__ == "__main__":
    for drawing in (hero, architecture, upload):
        drawing.draw()
