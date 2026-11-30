# Build the Workshop Before the Software Factory — Armin Ronacher, Earendil
**Author:** AI Engineer
**Source:** [https://www.youtube.com/watch?v=JNexz3Tbiu8](https://www.youtube.com/watch?v=JNexz3Tbiu8)

---

## Slide 1
![Slide 1](slides/slide_001.jpg)
*Timestamp: [0:00](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=0)*

<unk>music<Unk>.

---

## Slide 2
![Slide 2](slides/slide_002.jpg)
*Timestamp: [0:12](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=12)*

<UNK> <UNK>H My name is <unk>rmin, <unk>onacher and <unk>. Want to share with you a little bit? The lessons that we have learned from building software with agents and, in particular, <unk>, want to make a strong case for.

---

## Slide 3
![Slide 3](slides/slide_003.jpg)
*Timestamp: [0:22](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=22)*

Um, not so much. Building the factory as building the Atelier or Workshop. <Unk>nd, Um <unk>. Want to show some data with this from our own usage? ,, but in particular, <Unk>. Want to explain what <unk> mean by building?

---

## Slide 4
![Slide 4](slides/slide_004.jpg)
*Timestamp: [0:32](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=32)*

The Atelier or the workshop prior to building the software factory,. <unk>nd. Um <unk>. Think everybody here is being used has been using agents for quite a while and you have probably noticed that, uh, it is. We're sort of on an exponential curve in in what we can do with them. . <Unk>m. But the comparison that <Unk> want to give here is that you can be an amazing artist. And use the greatest and latest technology from <unk> machines to 3<unk> printers to just very good power tools. And it can increase the ambition of what you can do with your art. . <unk>nd <Unk> think we can also look at software a little bit in that sense. . <Unk>h. So less about building much more software and just building way more ambitious and high quality software. . <Unk>m So <unk>'m going to show you a little bit of what <unk> mean by that. <unk>m. And, um, you might know that <unk>rendelle is working on the <unk>y,<unk>oding agent,. <Unk>o. We have obviously a little bit of a horse in the race here of how we're looking at this. <unk>m. But <unk>, think what is probably quite interesting is that the <unk>y,<unk>oding agent has not really changed in a year on the.

---

## Slide 5
![Slide 5](slides/slide_005.jpg)
*Timestamp: [1:35](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=95)*

Core Harness. <Unk>t still has the same tools today as it did uh, in <unk>ecember last year. . <unk>nd <Unk> think this is interesting because it has become much more powerful purely as a effect of the models getting better. . <unk>nd So <Unk>'m much more capable today of what <unk> can do with <unk>y without any changes. Landing in the core functionality of what the harness is doing,. <unk>nd <Unk> think this is an interesting thing to reflect on. It means that we're all simultaneously getting better, even without landing any significant changes in how we're doing this. . <Unk>nd Um, you might have remembered throughout the last year and a half, maybe that? There were a lot of ideas of how you can prompt the machines better, or how you can do some interesting tricks. With the harness. <Unk>ery, few of them are still necessary. . <Unk>or Me. A good example here is that <Unk> was in love with <unk>y<Unk>uto<Unk>esearch, which was a plugin. That basically allowed an agent to drive towards a goal. Like improving performance. . <Unk>ut. If you use a present day state of the art model, you'll actually discover that the entire plugin is no longer necessary. . <Unk>o. There's a lot that is just happening in the models that is dramatically improving. How we're doing. . <Unk>o These machines are getting better..

---

## Slide 6
![Slide 6](slides/slide_006.jpg)
*Timestamp: [2:40](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=160)*

<unk>m and <unk> just want to show this from a couple of graphs. From basically my <unk>y sessions, where <unk> filtered them out to be have nothing but the default set. <Unk>nd, the total amount of corrections and <unk> used chef to analyze this, the total amount of corrections that <unk> had to do. UH, got down and down and down with every single model that got better and better. . <Unk>o <unk>'m <unk>'m pushing back a lot less against the The, The The The Agent. Um, with the latest model than <unk> did, uh, in <Unk>ecember last year,. <Unk>nd the same thing with, Like, how often <Unk>'m onboarding it? ., <Unk>m and <unk> think this to me was the most interesting way in which <unk> sort of.

---

## Slide 7
![Slide 7](slides/slide_007.jpg)
*Timestamp: [3:14](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=194)*

Analyzed my sessions, which is the average, so this is the <unk>90th percentile. But the 90th percentile of how long an agent was running in response to a task that <unk> gave it, Uh, with <Unk>pus 4.6 in <unk>ecember. Last year was about two and a half minutes. . <unk>nd. Now, with the latest models, they are on the 90th percentile, running for 14 minutes and more. <unk>nd. That does actually change something about how you want to work with a harness. . <Unk>ut Really. Again, nothing in <Unk>y has changed. And still, <unk>'m <unk>'m seeing this sort of different behavior of of how <Unk>'m using this. <unk>m.

---

## Slide 8
![Slide 8](slides/slide_008.jpg)
*Timestamp: [3:46](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=226)*

And this probably you have noticed in one form, another. If you're still using an agent, we kind of see what it's doing. You've probably noticed that the present day agents are much more likely to use <Unk>ash than any of the other tools that are being provided. . <UNK>ut Again, nothing has changed in how we configure the <unk>t's, just that there's a lot more emergent behavior coming from the models. . <unk>hat's missing here is <unk>stra and <unk>oul. <unk>hey actually look very similar to <Unk>pus. For my testing,. <unk> just didn't have enough data in my test. Set to show this nicely. <Unk>ou will notice that there's a little purple thing here. . <UNK> Want to talk about this? In the end,,, which is sort of code mode, is sort of slowly creeping up. . <Unk>ut. The core of this is even if you have a piece of infrastructure nowadays, that is sort of there and is doing a good job. ,. It's still changing as a result of the models..

---

## Slide 9
![Slide 9](slides/slide_009.jpg)
*Timestamp: [4:35](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=275)*

<unk>hat has not changed in the last year. , At least this is the case for me. , and <Unk> think this is the case for a lot of people. , is that we are still humans. <unk>e're still limited by our fundamental capabilities. <Unk>nd as we are being more ambitious and we're doing more of these machines. , We're <unk>'m not <unk>, don't want to say like we're the bottleneck,, but we are the thing that paces what they can do. . <Unk>nd in particular,, human attention is for me, at least, the limiting factor. And <unk>'m noticing this with largely in how coding agents are deployed in teams. , that this is so a stable amount of like attention that we have, that we have to work with. . <Unk>nd Starting a new project is getting incredibly easy with these agents. . <unk>nd, <unk>, think like, particularly when a new model comes out,. We're all super excited of trying the latest and greatest thing we can do. From 3<unk> games to new ways in which we automate things. . <Unk>ut maintaining them has not really gotten easier. . <Unk>ut. We are also increasingly taxing a lot of external systems that actually, in many ways, are not supposed to be part of this revolution. . <Unk> Think we all know that <unk>it<Unk>ub has a lot more commits being pushed up there? , A lot more repositories. <unk>ut <Unk>. Know quite a few people who have well established all the websites on the Internet that found a new life for agents. And they are totally not ready for the new volume that's coming from from us, kind of directly hitting them. . <Unk>o <unk> Just want to caution a little bit here in saying that when we are pushing things,, we are also accidentally simultaneously all of us pushing things. Um,,, which we're not really ready for. For what agents are doing,..

---

## Slide 10
![Slide 10](slides/slide_010.jpg)
*Timestamp: [6:08](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=368)*

<unk>m, And this to me,, <Unk> Think, is an interesting graph. Because, uh, the number of prompts that <unk>'m actively pushing over the year is is sort of flat. . <UNK> Know that like in some months it's a little bit higher, in some months it's a little bit lower. ,, But they're they're alternating between 120 190. Something like this prompts, uh, that <unk>'m pushing per day. . <unk>m,. But you can see that. The time that the agent was active for my use went from, like, less than my working day to many times my working day. . <unk>m, and this <Unk>ovember is not even over, right? <Unk>o. You can see that this is taking an exponential curve up. ., <unk>m,, and this here is the number of projects,. This is <unk>it repositories that <unk>'ve created over the last year. , And this is like, obviously, cumulatively going up. . <Unk>o <unk> have 141 different projects. That <unk> started,, but the number of projects <unk>'m committing on a regular cadence too. , Um,, which means like <Unk>'m committing for more than five days too, and <unk>'m <unk>'m returning to them also. , Um,, Is is pretty much flat with with between 10 15. Something like this., <Unk>m,, and <Unk> Have <Unk> have done this sort of an informal survey with a bunch of my friends as well. , And this seems to be a common trend that actually maintaining something regularly is tricky. . <Unk>nd, Um,, <Unk> had this discussion with a friend of mine, uh, in sort of in relation to this graph. And he said, Like,, Well, actually, <Unk> have an open source project that is now fully automated. . <Unk>o Uh, there's a issue tracker coming in,. There's a There's an agent that's set up to auto review,,, commit and send it Back. <Unk>nd. That is maybe a way to scale up, so you take the human out of the whole thing. ,. But actually, he also turned it off because eventually he didn't care about the project as much anymore. And he wanted his token specs to use them for other things. ., <unk>m,,. So our attention to an open source project matters, even if maybe we have automated, entirely. <Unk>o. If we stop using something where we have a tendency to no longer actually actively take care of it,..

---

## Slide 11
![Slide 11](slides/slide_011.jpg)
*Timestamp: [7:57](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=477)*

<unk>m, So if we're pushing towards, and <Unk> would make this argument, First. Figuring out how to make a really good workshop to build really high quality software. , There's a question of what matters. . <Unk>nd <Unk> Think for me,,. The three most important things to matter is, on the one hand,, to to really know when to push back against what an agent is doing. , telling it that this is the wrong way of doing it. . <Unk>nd <unk> think that this is a crucial skill because an agent is really rewarded in just completing a goal. . <Unk>nd. It is very easy to look at if it has succeeded in this goal or not. . <Unk>m and this we can sort of see it in the same way as the the <unk> environment. Maybe is rewarding the the model doing training. <Unk>m? But it doesn't mean that what is being actually delivered is something that we are intrinsically happy with over a longer period of time. . <Unk>nd This becomes tricky The more and more commits we're doing,, the larger and larger the software is going. . <Unk>t is very easy to basically create the <Unk>impson car of all the features in a software. <Unk>m. But actually, having something that intrinsically fits together where the internal complexity of a system does not is like, Um, explode, uh, still requires us to, um, to to work with it as it's working. . <Unk>nd <Unk> <unk> like to call this like true skill versus Agent Skill., <Unk>m. There is clearly a difference between someone who is an experienced software engineer, working with an agent and someone who is not an experienced software engineer. . <Unk>nd Um <unk>, think for me, the the truest form of this is that, uh, my son is now sending me pull requests on a project that we're doing together. . <Unk>nd. There's a very clear quality difference in what his contributions are because he is not a software engineer. . <Unk>m. But we're using the same system to prompt it. , right? <Unk>m and <Unk> have <unk>'ve noticed this myself in situations,, but <unk>'ve <unk>'ve heard this. Also, particularly from a lot of others,. <Unk>t is actually a very frustrating experience. If you're in a situation that really matters, and other people in the room are basically just going to their agent to answer a question. And no longer have a really under good understanding of either what their system is doing or that the fundamental problem that they're working on, they actually comprehend. . <unk>m. So there is a lot of in still understanding what you're doing. . <unk>m,. That also means that you kind of have to moderate the speed in which you're doing things to still work within your understanding. . <Unk>nd, One of the ways in which <unk> started doing this as my commits started going through the roof basically was <unk>. <unk> looked into. How are my trajectories of sessions going? And can <Unk> hook myself into a part before the end of it to find a consistent way for me to evaluate what's going on? . <Unk>nd. So, for instance,, <Unk> started, um, basically prompting the agent that before it's going towards the verification,,, which is typically around 70,<unk> of it. , to start producing me a really nice, short executive summaries and a nice typeset <unk> page. That can really understand what it's doing as it's finishing. . <unk>m,. Particularly with newer models,. It's no longer quite as horrible to read the text that comes out of it. . <Unk>m,. But this is one way in which <unk> found to balance out that <Unk>'m basically no longer reading the code in a lot of cases. . <Unk>m, And this <Unk> think is something that.

---

## Slide 12
![Slide 12](slides/slide_012.jpg)
*Timestamp: [11:10](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=670)*

Increasingly, is more important to me is to to to also show up with a little bit of a A guidance towards, Um, not writing all the software over and over. . <Unk>m, <unk>'m a huge believer in using few dependencies and writing more code yourself. . <UNK>O <UNK> Really like the Agent Revolution for for that element of it. <unk>m,. But in <unk>erman, we have this word called, which basically means uncontrolled growth. <unk>nd uncontrolled growth in software that is supposed to work together can have a lot of really negative consequences. . <Unk>m, You might have seen a blog post that was going around recently about a tar archive. That is has been crafted in a way that different tar implementations read it in different ways. . <unk>nd Um <unk> think this is a bit of a problem now? . <unk>m,. We for us to work together, we we really want to have standards. . <Unk>e Want to have, uh, common specifications. <unk>e Want to have common file formats? . <Unk>nd. We now can basically make an agent implement any format we want. . <Unk>ut they're going to be these differences. . <unk>nd What really makes it hard for us to agree on standards and what? What makes us work together on something often is not a technical challenge as much as it is a problem of. How do people agree on what is supposed to be in this file format, and how is it supposed to be implemented, and how is it supposed to be interpreted because there can be multiple interpretations of it? ., <Unk>m and <unk> really think that these open protocols and file formats are really important. Aspect. <Unk>m. You can imagine there is a future where we all have our own little <unk>hotoshop clones,. But we'll no longer be able to send file formats to each other because we have diverged too much. . <Unk>m. And this really comes down to this part that collaboration between humans is as hard as it has ever been. . <Unk>nd This is slowing us in a way down,,, right?, <Unk>m and <unk> think it's. It's important to sometimes resist this temptation of just having the agent solve the problem. And just taking a step back. And figuring out if this is maybe one of those problems where we should be working together with other people. . <Unk>m. It is for me coming from an open source background? Fascinating to see how little actually human collaboration is happening in open source projects now, and how many more projects end up with gazillions of forks because it's just easier to have a fork happen than to try to upstream changes. . <Unk>m So <unk> <unk> want to make a very strong?

---

## Slide 13
![Slide 13](slides/slide_013.jpg)
*Timestamp: [13:32](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=812)*

Argument for, UH, building software that strives towards excellence. <unk>nd <Unk> Understand that this is hard. <Unk>m we have, <unk> think, seen a pretty big explosion recently of verified software. <Unk>m. It's also very clear that this is in itself hard. <Unk>he The the technology stack is not right there yet where this works, but <Unk> think it is one of those areas where it's really worth pushing towards and seeing if this is maybe something that can help us over time, creating more, more stable software. . <Unk>m <Unk> Really, <unk>'m very happy with seeing so many people wanting to build fundamentally faster and more memory efficient software. . <Unk> think it's a great development. <unk>m. For years, <unk> was very frustrated with, Um, how little my <unk> usage actually goes to things that <Unk> think are worthwhile. . <Unk>nd. Now there's a significant trend of people trying to rebuild things in a native language rather than, for instance, just building another electron wrapper. . <Unk>o All of those things are really cool. DEvELOpmEnts. , Um, but they're in many ways still building up on technology that we have created before times. . <Unk> really like <Unk>ust., <unk> like that. There is now a trend towards building memory safe software. . <UnK> Think you've probably all been exposed to what happens with, Yeah,, good models finding security issues. . <Unk>o There's a strong argument towards that. <Unk>m and it. It now has also led to people that would never have picked that language before to actually give it a try. Because it delivers some value that now can, in quote, come for free. . <Unk>m on the last part, <unk> Want to talk a little bit about? Maybe there is something by harness can do something, and this is less so much for me to say. Hey, here's the thing that a path that we are on as to give you some idea of maybe where some of the challenges are as we're.

---

## Slide 14
![Slide 14](slides/slide_014.jpg)
*Timestamp: [15:13](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=913)*

Pushing this task to be much more long running. . <Unk>m. The first one is if if if you have a task that only takes two minutes to run, you're kind of willing to babysit it. And if it breaks and it, it ends early. Or it doesn't run to completion, or you have to restart the agent to just restart it manually and tell it to continue. . <unk>ight? <unk>o. It's like we have. We have largely been working in environment for quite a while where that was acceptable. . <UNK>F. You now have automated agents running on thousands of issues overnight. You want to have an agent actually be able to restart itself. . <unk>ecause. We're pretty big believers on this concept of durable agents,,, also durable agents that create durable workflows when they orchestrate themselves. In a way where you can start it,, stop it,, you can suspend it,, you can bring it back. . <Unk>nd This. Not just because we have this longer running tasks,, but also because there's a lot of inefficiency in what we're doing. And, um, we are all compute, constrained,,. We are all constrained in terms of the cost of inference and being able to be a little bit more intelligent about how we're doing this. <Unk> think it's really interesting. , and <Unk> wish more people would be pushing towards that. <Unk>or Instance, If you pay raw token costs,, you get a pretty significant discount on Flex scheduling. . <Unk>ut. That means that maybe for minutes, no token is coming. , Right? <Unk>nd. So then you want to suspend your agent, you want to suspend also your Sandbox, and actually not waste the other resources that are also expensive. . <Unk>o This is one part where <unk> do think beyond the quality of the models, because the models are getting so good now. ,. We might want to rethink a little bit of how we are using these resources intelligently. . <Unk>nd The second thing is, Um, you probably know that when? When? When <Unk>i came out,, there was a pretty big motivation to say, Like, Bash is everything that you have to run. . <Unk>nd This is still largely what we believe. . <Unk>ut. Now we also see that there is an emergence of desire to orchestrate. Sub agents, a desire to use models which are not <unk>s,, like decision models or or classifier models like <unk>eff,., <Unk>nd. In those cases, you need to start composing workflows. . <UNK>nd This <unk> think originally came from the folks from <Unk>loudflare to say Like in In. Instead of having thousands of tools being put into the code into the context,,, What if we just give the agent? In addition to <Unk>ava<Unk>cript, in addition to bash <Unk>ava<Unk>cript to run and have all the tool calls that the agent would natively do happen via <unk>ava<Unk>cript,,. And then you can orchestrate them better. . <Unk>nd This has gone from a curiosity, <unk> think in many ways, to something that is fundamentally shockingly useful. . <Unk>nd. This means that now the harness in many cases,, and this is definitely the case already in <unk>odex,. You can do it in <Unk>i and many other harnesses at this point. , You can have the harness orchestrate very large invocations of tool calls without having to go through the inefficient context. . <Unk>nd. This does require a little bit of a rethinking of how you're doing things..

---

## Slide 15
![Slide 15](slides/slide_015.jpg)
*Timestamp: [18:12](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=1092)*

<unk>nd It also allows you to to use classifier models. . <unk>nd <Unk> Think this is the other big part that really changed how <unk> was looking at how far <unk> can push certain technology. , Because you're not being penalized for not having an active <unk> cache. , Um, but they're also very cheap and very fast. ., <Unk>nd. They allow you now to take certain problems that previously were just too expensive or too slow to do. , to have a decision model do this. <unk>nd The way <Unk> think you should be thinking on this is that when you have code mode,. What the harness can do is it can create a little workflow that can have decision points along the way. Where, if you, for instance, have to crunch through 3,000 incoming customer support requests and you have to make decisions along the way. If this is being sent towards having an agent, work on it,, towards requiring more feedback from a customer,, you can have the agent create basically an on demand workflow. And then for every single. If condition that it's doing,, it's just going through <Unk>eff. <Unk>nd. Then you can crunch through thousands of issues for very little time in no time in your coding agent that previously that would have taken you hours. . <Unk>m. So with this, Um, <unk>, just want you to.

---

## Slide 16
![Slide 16](slides/slide_016.jpg)
*Timestamp: [19:18](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=1158)*

Leave this idea. <unk>ow that we can build everything. , Maybe we should not, Um, but we should really <unk>, think, push towards much more enjoyable. And, um, in many ways, much more ambitious software.

---

## Slide 17
![Slide 17](slides/slide_017.jpg)
*Timestamp: [19:32](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=1172)*

Than we have been doing before. . <unk>hank, you..

---

## Slide 18
![Slide 18](slides/slide_018.jpg)
*Timestamp: [19:42](https://www.youtube.com/watch?v=JNexz3Tbiu8&t=1182)*

*(no transcript for this slide)*

---
