i am getting a new kindle soon.
dont get me wrong. i like books. but i have to triple stack my shelves
and you cant easily highlight or search a word on a real book

but that got me to dig out my old kindle
still dirty
and try to jailbreak it
i dont care if i brick it anymore. and apparenlty its a "reversable mod"
so there are a few good videos that explain the process and why you would do it.
epubs, amazon, you dont own anything yayaya

but all i want to do is hack it; for fun and profit
for starters. i want to see what i am working with. i want to know the ram and cpu. what is the dev scene like.

but first, the jailbreak
its actually pretty easy. once you know what to do...
i feel like this isnt well documented for someone who hasnt jailbroken before. so let me explain what i would have liked to know.

first, the website is https://kindlemodding.org/jailbreaking/.
first, you may want to fill up the drive to prevent auto updates. they make this pretty easy to understand
the next big thing is WHICH jailbreak. you have many options.
it honestly depends on many factors.

the website have [find my jailbreak](https://kindlemodding.org/jailbreak-wizard.html). which walks you through which to choose.
see. a device can have many jailbreaks, that exploit the system in different ways to give you full access. the one for you depends on the version of firmware and device. as well as how much work you want to do.

i did SpiderCat, for mine. i installed it like the other things and how they told me. then ran it
... and nothing happened. like the device is slow, and they say it may appear like nothing is happening. but still
i ran it a few times. after a while, it started to DO STUFF. not sure what exactly i did. cant remember, cant be bothered.

again. it took a while. but after that. i had it.

i installed the package manager to install stuff. and tried some programs, but none worked.

this is known. versions change. and you are at the whim of people who do this for fun. some projects are untouched for years.

i also couldnt figure out how to write code for it. it was confusing.

so i gave up. and moved on. sad, i couldnt get it to run doom, or play bad apple. or do something of my own design.

i dont even know how to ssh into it or anything. no good help or docs.



one day at work, while waiting for [redacted] stuff to [redacted]. i thought. maybe i can ask the clankers. and maybe i try another language, like rust or go.

see, c, is a confusing mess of programs, tool chains, linkers, and sdk's. if you dont know what that stuff is, keep it that way.
turns out, while c requires you do reverse and rip apart the code of the kindle, staticly linked languages, dont.



i didnt mention this. but the kindle is just a stripped down version of linux with busybox. think of it like alpine. which is pretty intuitive i guess. it then has a custom sdk for the ui and books. it uses GTK2 and java with a big proprietary amazonian bow.

but you dont NEED to use their bespoke system. you can raw dog the framebuffer and touch events if you want. remember its just linux, everything is a file, as they say.

and the cpu. nothing special either. you just compile for armv7. 32bit, linux, arm. imagine it like a phone, like android.

so i started writing go code. its static and forgiving. i can bash something out.

i decided to make a "This Kindle". a play on "this pc" from windows.
i just want the stats of the system. see what im really working with

i got some ai help. and worked out how to make a program. and it just works. the simple golang hello world compiled for the proper system setup. "that was ez"



now, how to get this on the system. well, you have to use JOBMAN. the new kindle runner that no one talks about. or its because i skimmed the docs and missed it.

KUAL isnt a thing anymore. and the ai likes to think it is. i install jobman with kpm.
btw, kpm is the kindle package manager. i had it installed because they told me to in the jailbreak.

i had issues with jobman installing. i couldnt read the error fast enough. but after i recorded it on my phone. i saw it was a 404.




is it dead. no wait. i still have wifi off from the jailbreaking -_-

ok. and now i can install everythinng without moving around binaries.

i now have ssh. a terminal. no crappy eink keyboard


i put the program on, and it works.

you can even do some shell programming with easy access to amazon commands.

but now for a real ui and program. i got to work on making the ai work. i got a ui, and tada. it looks so nice.
and it really went to work. it looks nice. it uses the system fonts. and its still all pure golang. no c, no amazon.

{walk through it a bit}

to run it i am using jobman and ssh to ssh my file over and run it. i just need to run the program. or the shell script for the setup.

but how do i pack it. kpm isnt clear on this. they only say how to install a public package
so i read the source code and found out how to install a local package.

i packaged it, like the python script does, and uploaded it. then ran it, and again, tada. it just works.

they really need better docks



now what. well. i have plan for game. now that i know the basics. nothing complex. just something silly and simple. i cant get money off it. 

i have some plans. but i think this is enough for now. so maybe keep an eye out for how i make the game.

for that one, i will focus more on the code. rather than the rough process.
