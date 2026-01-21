.PHONY: build package-linux package-windows clean

APP_NAME=Foxxy
ICON=icon.png

build:
	go build -o foxxy .

package-linux:
	fyne package -os linux -name $(APP_NAME) -icon $(ICON)

package-windows:
	fyne package -os windows -name $(APP_NAME) -icon $(ICON)

clean:
	rm -f foxxy
	rm -f *.deb
	rm -f *.exe
	rm -f *.tar.gz
