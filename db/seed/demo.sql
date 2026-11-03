INSERT INTO users (id, email, username, password_hash) VALUES
	(1, 'alice@example.com', 'Alice', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(2, 'mark@example.com', 'Mark', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(3, 'sophie@example.com', 'Sophie', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(4, 'daniel@example.com', 'Daniel', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(5, 'emma@example.com', 'Emma', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(6, 'michael@example.com', 'Michael', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS'),
	(7, 'anna@example.com', 'Anna', '$2a$10$WuLxdw14d/LSikkn5WJTle7Y0uZjx52EDpXHMe41Em7.sI4.9XnRS');

INSERT INTO posts (id, user_id, title, content, created_at) VALUES
	(1, 1, 'What did you think about the ending?', 'I have just finished the final chapter and I''m not sure how I feel about the ending. Was the protagonist actually free, or was it another form of imprisonment?', datetime('now', '-2 hours')),
	(2, 4, 'Books similar to The Name of the Rose?', 'I''m looking for historical mysteries with strong philosophical or literary elements. Any recommendations?', datetime('now', '-5 hours')),
	(3, 6, 'The role of unreliable narrators', 'Which books do you think use unreliable narration particularly well?', datetime('now', '-24 hours'));

INSERT INTO posts (id, user_id, title, content, created_at) VALUES
	(4, 3, 'Kipling meets Mark Twain: Tom Sawyer, autobiography and conscience', 'From Rudyard Kipling''s 1890 interview with Mark Twain in Elmira, New York:

Growing bold, and feeling that I had a few hundred thousand folk at my back, I demanded whether Tom Sawyer married Judge Thatcher''s daughter and whether we were ever going to hear of Tom Sawyer as a man.

"I haven''t decided," quoth Mark Twain, getting up, filling his pipe, and walking up and down the room in his slippers. "I have a notion of writing the sequel to Tom Sawyer in two ways. In one I would make him rise to great honour and go to Congress, and in the other I should hang him. Then the friends and enemies of the book could take their choice."

Here I lost my reverence completely, and protested against any theory of the sort, because, to me at least, Tom Sawyer was real.

"Oh, he is real," said Mark Twain. "He''s all the boy that I have known or recollect; but that would be a good way of ending the book"; then, turning round, "because, when you come to think of it, neither religion, training, nor education avails anything against the force of circumstances that drive a man. Suppose we took the next four and twenty years of Tom Sawyer''s life, and gave a little joggle to the circumstances that controlled him. He would, logically and according to the joggle, turn out a rip or an angel."

"Do you believe that, then?"

"I think so. Isn''t it what you call Kismet?"

"Yes; but don''t give him two joggles and show the result, because he isn''t your property any more. He belongs to us."

He laughed--a large, wholesome laugh--and this began a dissertation on the rights of a man to do what he liked with his own creations, which being a matter of purely professional interest, I will mercifully omit.

Returning to the big chair, he, speaking of truth and the like in literature, said that an autobiography was the one work in which a man, against his own will and in spite of his utmost striving to the contrary, revealed himself in his true light to the world.

"A good deal of your life on the Mississippi is autobiographical, isn''t it?" I asked.

"As near as it can be--when a man is writing to a book and about himself. But in genuine autobiography, I believe it is impossible for a man to tell the truth about himself or to avoid impressing the reader with the truth about himself.

"I made an experiment once. I got a friend of mine--a man painfully given to speak the truth on all occasions--a man who wouldn''t dream of telling a lie--and I made him write his autobiography for his own amusement and mine. He did it. The manuscript would have made an octavo volume, but--good, honest man that he was--in every single detail of his life that I knew about he turned out, on paper, a formidable liar. He could not help himself.

"It is not in human nature to write the truth about itself. None the less the reader gets a general impression from an autobiography whether the man is a fraud or a good man. The reader can''t give his reasons any more than a man can explain why a woman struck him as being lovely when he doesn''t remember her hair, eyes, teeth, or figure. And the impression that the reader gets is a correct one."

"Do you ever intend to write an autobiography?"

"If I do, it will be as other men have done--with the most earnest desire to make myself out to be the better man in every little business that has been to my discredit; and I shall fail, like the others, to make my readers believe anything except the truth."

Source: Rudyard Kipling, "An Interview with Mark Twain", From Sea to Sea (1899). Public domain. https://www.gutenberg.org/ebooks/32977', datetime('now', '-3 hours')),
	(5, 5, 'Goethe''s advice to a young writer: small works first', 'Johann Peter Eckermann wrote down his talks with Goethe. This is the entry for 18 September 1823:

Thursday, September 18.--"The world is so great and rich, and life so full of variety, that you can never want occasions for poems. But they must all be occasional poems; that is to say, reality must give both impulse and material for their production. A particular case becomes universal and poetic by the very circumstance that it is treated by a poet. All my poems are occasional poems, suggested by real life, and having therein a firm foundation. I attach no value to poems snatched out of the air.

"Let no one say that reality wants poetical interest; for in this the poet proves his vocation, that he has the art to win from a common subject an interesting side. Reality must give the motive, the points to be expressed, the kernel, as I may say; but to work out of it a beautiful, animated whole, belongs to the poet. You know Fürnstein, called the Poet of Nature; he has written the prettiest poem possible, on the cultivation of hops.

"I have now proposed to him to make songs for the different crafts of working-men, particularly a weaver''s song, and I am sure he will do it well, for he has lived among such people from his youth; he understands the subject thoroughly, and is therefore master of his material. That is exactly the advantage of small works; you need only choose those subjects of which you are master. With a great poem, this cannot be: no part can be evaded; all which belongs to the animation of the whole, and is interwoven into the plan, must be represented with precision. In youth, however, the knowledge of things is only one-sided. A great work requires many-sidedness, and on that rock the young author splits."

I told Goethe that I had contemplated writing a great poem upon the seasons, in which I might interweave the employments and amusements of all classes. "Here is the very case in point," replied Goethe; "you may succeed in many parts, but fail in others which refer to what you have not duly investigated. Perhaps you would do the fisherman well, and the huntsman ill; and if you fail anywhere, the whole is a failure, however good single parts may be, and you have not produced a perfect work. Give separately the single parts to which you are equal, and you make sure of something good.

"I especially warn you against great inventions of your own; for then you would try to give a view of things, and for that purpose youth is seldom ripe. Further, character and views detach themselves as sides from the poet''s mind, and deprive him of the fulness requisite for future productions. And, finally, how much time is lost in invention, internal arrangement, and combination, for which nobody thanks us, even supposing our work is happily accomplished.

"With a given material, on the other hand, all goes easier and better. Facts and characters being provided, the poet has only the task of animating the whole. He preserves his own fulness, for he needs to part with but little of himself, and there is much less loss of time and power, since he has only the trouble of execution. Indeed, I would advise the choice of subjects which have been worked before. How many Iphigenias have been written! yet they are all different, for each writer considers and arranges the subject differently; namely, after his own fashion.

"But, for the present, you had better lay aside all great undertakings. You have striven long enough; it is time that you should enter into the cheerful period of life, and for the attainment of this, the working out

Source: J. P. Eckermann, Conversations with Goethe, translated by John Oxenford (1850). Public domain. https://www.gutenberg.org/ebooks/11366', datetime('now', '-8 hours')),
	(6, 7, 'Are detective stories real literature?', 'G. K. Chesterton defended the genre back in 1901. Here is his full essay:

In attempting to reach the genuine psychological reason for the popularity of detective stories, it is necessary to rid ourselves of many mere phrases. It is not true, for example, that the populace prefer bad literature to good, and accept detective stories because they are bad literature. The mere absence of artistic subtlety does not make a book popular. Bradshaw''s Railway Guide contains few gleams of psychological comedy, yet it is not read aloud uproariously on winter evenings. If detective stories are read with more exuberance than railway guides, it is certainly because they are more artistic. Many good books have fortunately been popular; many bad books, still more fortunately, have been unpopular. A good detective story would probably be even more popular than a bad one. The trouble in this matter is that many people do not realize that there is such a thing as a good detective story; it is to them like speaking of a good devil. To write a story about a burglary is, in their eyes, a sort of spiritual manner of committing it. To persons of somewhat weak sensibility this is natural enough; it must be confessed that many detective stories are as full of sensational crime as one of Shakespeare''s plays.

There is, however, between a good detective story and a bad detective story as much, or, rather more, difference than there is between a good epic and a bad one. Not only is a detective story a perfectly legitimate form of art, but it has certain definite and real advantages as an agent of the public weal.

The first essential value of the detective story lies in this, that it is the earliest and only form of popular literature in which is expressed some sense of the poetry of modern life. Men lived among mighty mountains and eternal forests for ages before they realized that they were poetical; it may reasonably be inferred that some of our descendants may see the chimney-pots as rich a purple as the mountain-peaks, and find the lamp-posts as old and natural as the trees. Of this realization of a great city itself as something wild and obvious the detective story is certainly the ''Iliad.'' No one can have failed to notice that in these stories the hero or the investigator crosses London with something of the loneliness and liberty of a prince in a tale of elfland, that in the course of that incalculable journey the casual omnibus assumes the primal colours of a fairy ship. The lights of the city begin to glow like innumerable goblin eyes, since they are the guardians of some secret, however crude, which the writer knows and the reader does not. Every twist of the road is like a finger pointing to it; every fantastic skyline of chimney-pots seems wildly and derisively signalling the meaning of the mystery.

This realization of the poetry of London is not a small thing. A city is, properly speaking, more poetic even than a countryside, for while Nature is a chaos of unconscious forces, a city is a chaos of conscious ones. The crest of the flower or the pattern of the lichen may or may not be significant symbols. But there is no stone in the street and no brick in the wall that is not actually a deliberate symbol--a message from some man, as much as if it were a telegram or a post-card. The narrowest street possesses, in every crook and twist of its intention, the soul of the man who built it, perhaps long in his grave. Every brick has as human a hieroglyph as if it were a graven brick of Babylon; every slate on the roof is as educational a document as if it were a slate covered with addition and subtraction sums. Anything which tends, even under the fantastic form of the minutiae of Sherlock Holmes, to assert this romance of detail in civilization, to emphasize this unfathomably human character in flints and tiles, is a good thing. It is good that the average man should fall into the habit of looking imaginatively at ten men in the street even if it is only on the chance that the eleventh might be a notorious thief. We may dream, perhaps, that it might be possible to have another and higher romance of London, that men''s souls have stranger adventures than their bodies, and that it would be harder and more exciting to hunt their virtues than to hunt their crimes. But since our great authors (with the admirable exception of Stevenson) decline to write of that thrilling mood and moment when the eyes of the great city, like the eyes of a cat, begin to flame in the dark, we must give fair credit to the popular literature which, amid a babble of pedantry and preciosity, declines to regard the present as prosaic or the common as commonplace. Popular art in all ages has been interested in contemporary manners and costume; it dressed the groups around the Crucifixion in the garb of Florentine gentlefolk or Flemish burghers. In the last century it was the custom for distinguished actors to present Macbeth in a powdered wig and ruffles. How far we are ourselves in this age from such conviction of the poetry of our own life and manners may easily be conceived by anyone who chooses to imagine a

Source: G. K. Chesterton, "A Defence of Detective Stories", The Defendant (1901). Public domain. https://www.gutenberg.org/ebooks/12245', datetime('now', '-12 hours')),
	(7, 2, 'Hamlet''s temperament: where are the seeds of danger?', 'A. C. Bradley on Hamlet''s character, from his 1904 lectures:

Where then are we to look for the seeds of danger?

(1) Trying to reconstruct from the Hamlet of the play, one would not judge that his temperament was melancholy in the present sense of the word; there seems nothing to show that; but one would judge that by temperament he was inclined to nervous instability, to rapid and perhaps extreme changes of feeling and mood, and that he was disposed to be, for the time, absorbed in the feeling or mood that possessed him, whether it were joyous or depressed. This temperament the Elizabethans would have called melancholic; and Hamlet seems to be an example of it, as Lear is of a temperament mixedly choleric and sanguine. And the doctrine of temperaments was so familiar in Shakespeare''s time--as Burton, and earlier prose-writers, and many of the dramatists show--that Shakespeare may quite well have given this temperament to Hamlet consciously and deliberately. Of melancholy in its developed form, a habit, not a mere temperament, he often speaks. He more than once laughs at the passing and half-fictitious melancholy of youth and love; in Don John in Much Ado he had sketched the sour and surly melancholy of discontent; in Jaques a whimsical self-pleasing melancholy; in Antonio in the Merchant of Venice a quiet but deep melancholy, for which neither the victim nor his friends can assign any cause. He gives to Hamlet a temperament which would not develop into melancholy unless under some exceptional strain, but which still involved a danger. In the play we see the danger realised, and find a melancholy quite unlike any that Shakespeare had as yet depicted, because the temperament of Hamlet is quite different.

Source: A. C. Bradley, Shakespearean Tragedy, Lecture III (1904). Public domain. https://www.gutenberg.org/ebooks/16966', datetime('now', '-30 hours')),
	(8, 4, 'Start with the classics, not with new releases?', 'Arnold Bennett''s advice for readers who want to form their literary taste:

The reason why you must avoid modern works at the beginning is simply that you are not in a position to choose among modern works. Nobody at all is quite in a position to choose with certainty among modern works. To sift the wheat from the chaff is a process that takes an exceedingly long time. Modern works have to pass before the bar of the taste of successive generations. Whereas, with classics, which have been through the ordeal, almost the reverse is the case. Your taste has to pass before the bar of the classics. That is the point. If you differ with a classic, it is you who are wrong, and not the book. If you differ with a modern work, you may be wrong or you may be right, but no judge is authoritative enough to decide. Your taste is unformed. It needs guidance, and it needs authoritative guidance. Into the business of forming literary taste faith enters. You probably will not specially care for a particular classic at first. If you did care for it at first, your taste, so far as that classic is concerned, would be formed, and our hypothesis is that your taste is not formed. How are you to arrive at the stage of caring for it? Chiefly, of course, by examining it and honestly trying to understand it. But this process is materially helped by an act of faith, by the frame of mind which says: "I know on the highest authority that this thing is fine, that it is capable of giving me pleasure. Hence I am determined to find pleasure in it." Believe me that faith counts enormously in the development of that wide taste which is the instrument of wide pleasures. But it must be faith founded on unassailable authority.

Source: Arnold Bennett, Literary Taste: How to Form It (1909), Chapter IV. Public domain. https://www.gutenberg.org/ebooks/3640', datetime('now', '-48 hours'));

INSERT INTO posts (id, user_id, title, content, created_at) VALUES
	(9, 1, 'Goethe on borrowing: "What is there is mine"', 'Eckermann records a talk with Goethe and Professor Riemer in 1825. The question: is it wrong for a poet to take a scene from another book?

Professor Riemer was announced, Rehbein took leave, and Riemer sat down with us. The conversation still turned on the _motives_ of the Servian love-poems. Riemer was acquainted with the topic, and made the remark that, according to the table of contents given above, not only could poems be made, but that the same motives had been already used by the Germans, without any knowledge that they had been treated in Servia. He mentioned some poems of his own, and I mentioned some poems by Goethe, which had occurred to me during the reading.

"The world," said Goethe, "remains always the same; situations are repeated; one people lives, loves, and feels like another; why should not one poet write like another? The situations of life are alike; why, then, should those of poems be unlike?"

"This very similarity in life and sensation," said Riemer, "makes us all able to appreciate the poetry of other nations. If this were not the case, we should never know what foreign poems were about."

"I am, therefore," said I, "always surprised at the learned, who seem to suppose that poetizing proceeds not from life to the poem, but from the book to the poem. They are always saying, ''He got this here; he got that there.'' If, for instance, they find passages in Shakespeare which are also to be found in the ancients, they say he must have taken them from the ancients. Thus there is a situation in Shakespeare, where, on the sight of a beautiful girl, the parents are congratulated who call her daughter, and the youth who will lead her home as his bride. And because the same thing occurs in Homer, Shakespeare, forsooth, has taken it from Homer. How odd! As if one had to go so far for such things, and did not have them before one''s eyes, feel them and utter them every day." "Ah, yes," said Goethe, "it is very ridiculous."

"Lord Byron, too," said I, "is no wiser, when he takes _Faust_ to pieces, and thinks you found one thing here, the other there."

"The greater part of those fine things cited by Lord Byron," said Goethe, "I have never even read, much less did I think of them, when I was writing _Faust_. But Lord Byron is great only as a poet; as soon as he reflects, he is a child. He knows not how to help himself against the stupid attacks of the same kind made upon him by his own countrymen. He ought to have expressed himself more strongly against them. ''What is there is mine,'' he should have said, ''and whether I got it from a book or from life, is of no consequence; the only point is, whether I have made a right use of it.'' Walter Scott used a scene from my _Egmont_, and he had a right to do so; and because he did it well, he deserves praise. He has also copied the character of my Mignon in one of his romances; but whether with equal judgment, is another question. Lord Byron''s transformed Devil is a continuation of Mephistopheles, and quite right too. If, from the whim of originality, he had departed from the model, he would certainly have fared worse. Thus, my Mephistopheles sings a song from Shakespeare, and why should he not? Why should I give myself the trouble of inventing one of my own, when this said just what was wanted. If, too, the prologue to my _Faust_ is something like the beginning of Job, that is again quite right, and I am rather to be praised than censured."

Source: J. P. Eckermann, Conversations with Goethe, translated by John Oxenford (1850). Public domain. https://www.gutenberg.org/ebooks/11366', datetime('now', '-6 hours')),
	(10, 6, 'Dr Johnson on Richardson and Fielding', 'James Boswell wrote down two talks where Samuel Johnson compares Richardson and Fielding. The first talk is from 1768, at Oxford. The second is from 1772, in London.

Talking of some of the modern plays, he said False Delicacy was totally void of character. He praised Goldsmith''s Good-natured Man; said, it was the best comedy that had appeared since The Provoked Husband, and that there had not been of late any such character exhibited on the stage as that of Croaker. I observed it was the Suspirius of his Rambler. He said, Goldsmith had owned he had borrowed it from thence. ''Sir, (continued he,) there is all the difference in the world between characters of nature and characters of manners; and THERE is the difference between the characters of Fielding and those of Richardson. Characters of manners are very entertaining; but they are to be understood by a more superficial observer than characters of nature, where a man must dive into the recesses of the human heart.''

It always appeared to me that he estimated the compositions of Richardson too highly, and that he had an unreasonable prejudice against Fielding. In comparing those two writers, he used this expression: ''that there was as great a difference between them as between a man who knew how a watch was made, and a man who could tell the hour by looking on the dial-plate.''

Fielding being mentioned, Johnson exclaimed, ''he was a blockhead;'' and upon my expressing my astonishment at so strange an assertion, he said, ''What I mean by his being a blockhead is that he was a barren rascal.'' BOSWELL. ''Will you not allow, Sir, that he draws very natural pictures of human life?'' JOHNSON. ''Why, Sir, it is of very low life. Richardson used to say, that had he not known who Fielding was, he should have believed he was an ostler. Sir, there is more knowledge of the heart in one letter of Richardson''s, than in all Tom Jones. I, indeed, never read Joseph Andrews.'' ERSKINE. ''Surely, Sir, Richardson is very tedious.'' JOHNSON. ''Why, Sir, if you were to read Richardson for the story, your impatience would be so much fretted that you would hang yourself. But you must read him for the sentiment, and consider the story as only giving occasion to the sentiment.''

Source: James Boswell, The Life of Samuel Johnson (1791). Public domain. https://www.gutenberg.org/ebooks/1564', datetime('now', '-10 hours')),
	(11, 3, 'Johnson: read as inclination leads you', 'Boswell on an evening with Samuel Johnson in 1763. Do you follow a reading plan, or do you read what you like?

He enlarged very convincingly upon the excellence of rhyme over blank verse in English poetry. I mentioned to him that Dr. Adam Smith, in his lectures upon composition, when I studied under him in the College of Glasgow, had maintained the same opinion strenuously, and I repeated some of his arguments. JOHNSON. ''Sir, I was once in company with Smith, and we did not take to each other; but had I known that he loved rhyme as much as you tell me he does, I should have HUGGED him.''

''Idleness is a disease which must be combated; but I would not advise a rigid adherence to a particular plan of study. I myself have never persisted in any plan for two days together. A man ought to read just as inclination leads him; for what he reads as a task will do him little good. A young man should read five hours in a day, and so may acquire a great deal of knowledge.''

Source: James Boswell, The Life of Samuel Johnson (1791). Public domain. https://www.gutenberg.org/ebooks/1564', datetime('now', '-20 hours')),
	(12, 2, 'Coleridge on Shakespeare, Crabbe and Southey', 'From the Table Talk of Samuel Taylor Coleridge, 5 March 1834. His nephew wrote down what Coleridge said:

Shakspeare''s intellectual action is wholly unlike that of Ben Jonson or Beaumont and Fletcher. The latter see the totality of a sentence or passage, and then project it entire. Shakspeare goes on creating, and evolving B. out of A., and C. out of B., and so on, just as a serpent moves, which makes a fulcrum of its own body, and seems for ever twisting and untwisting its own strength.

I think Crabbe and Southey are something alike; but Crabbe''s poems are founded on observation and real life--Southey''s on fancy and books. In facility they are equal, though Crabbe''s English is of course not upon a level with Southey''s, which is next door to faultless. But in Crabbe there is an absolute defect of the high imagination; he gives me little or no pleasure: yet, no doubt, he has much power of a certain kind, and it is good to cultivate, even at some pains, a catholic taste in literature. I read all sorts of books with some pleasure except modern sermons and treatises on political economy.

I have received a great deal of pleasure from some of the modern novels, especially Captain Marryat''s "Peter Simple." That book is nearer Smollett than any I remember. And "Tom Cringle''s Log" in Blackwood is also most excellent.

Source: Samuel Taylor Coleridge, Specimens of the Table Talk (1835). Public domain. https://www.gutenberg.org/ebooks/8489', datetime('now', '-26 hours')),
	(13, 7, 'Coleridge: Chaucer is not obsolete', 'Coleridge''s Table Talk, 15 March 1834. Should modern readers still read Chaucer in the original?

I take unceasing delight in Chaucer. His manly cheerfulness is especially delicious to me in my old age. How exquisitely tender he is, and yet how perfectly free from the least touch of sickly melancholy or morbid drooping! The sympathy of the poet with the subjects of his poetry is particularly remarkable in Shakspeare and Chaucer; but what the first effects by a strong act of imagination and mental metamorphosis, the last does without any effort, merely by the inborn kindly joyousness of his nature. How well we seem to know Chaucer! How absolutely nothing do we know of Shakspeare!

I cannot in the least allow any necessity for Chaucer''s poetry, especially the Canterbury Tales, being considered obsolete. Let a few plain rules be given for sounding the final _è_ of syllables, and for expressing the termination of such words as _ocëan_, and _natiön_, &c. as dissyllables,--or let the syllables to be sounded in such cases be marked by a competent metrist. This simple expedient would, with a very few trifling exceptions, where the errors are inveterate, enable any reader to feel the perfect smoothness and harmony of Chaucer''s verse.

As to understanding his language, if you read twenty pages with a good glossary, you surely can find no further difficulty, even as it is; but I should have no objection to see this done:--Strike out those words which are now obsolete, and I will venture to say that I will replace every one of them by words still in use out of Chaucer himself, or Gower his disciple. I don''t want this myself: I rather like to see the significant terms which Chaucer unsuccessfully offered as candidates for admission into our language; but surely so very slight a change of the text may well be pardoned, even by black--_letterati_, for the purpose of restoring so great a poet to his ancient and most deserved popularity.

Shakspeare is of no age. It is idle to endeavour to support his phrases by quotations from Ben Jonson, Beaumont and Fletcher, &c. His language is entirely his own, and the younger dramatists imitated him. The construction of Shakspeare''s sentences, whether in verse or prose, is the necessary and homogeneous vehicle of his peculiar manner of thinking. His is not the style of the age. More particularly, Shakspeare''s blank verse is an absolutely new creation.

Source: Samuel Taylor Coleridge, Specimens of the Table Talk (1835). Public domain. https://www.gutenberg.org/ebooks/8489', datetime('now', '-36 hours')),
	(14, 4, 'Goethe: why do young French writers mature so fast?', 'Eckermann and Goethe talk about the young critic Ampère on 3 May 1827:

"I can well comprehend," said I, "that a person may be young and may still produce something of importance--like Mérimée, for instance, who wrote excellent pieces in his twentieth year; but that any one at so early an age should have at his command such a comprehensive view, and such deep insight, as to attain such mature judgment as the gentlemen of the _Globe_, is to me something entirely new."

"To you, in your Heath," returned Goethe, "it has not been so easy; and we others also, in Central Germany, have been forced to buy our little wisdom dearly enough. Then we all lead a very isolated miserable sort of life! From the people, properly so called, we derive very little culture. Our talents and men of brains are scattered over the whole of Germany. One is in Vienna, another in Berlin, another in Königsberg, another in Bonn or Düseldorf--all about a hundred miles apart from one another, so that personal contact and personal exchange of thought may be considered as rarities. I feel what this must be, when such men as Alexander von Humboldt come here, and in one single day lead me nearer to what I am seeking and what I require to know than I should have done for years in my own solitary way."

"But now conceive a city like Paris, where the highest talents of a great kingdom are all assembled in a single spot, and by daily intercourse, strife, and emulation, mutually instruct and advance each other; where the best works, both of nature and art, from all the kingdoms of the earth, are open to daily inspection; conceive this metropolis of the world, I say, where every walk over a bridge or across a square recalls some mighty past, and where some historical event is connected with every corner of a street. In addition to all this, conceive not the Paris of a dull, spiritless time, but the Paris of the nineteenth century, in which, during three generations, such men as Molière, Voltaire, Diderot, and the like, have kept up such a current of intellect as cannot be found twice in a single spot in the whole world, and you will comprehend that a man of talent like Ampere, who has grown up amid such abundance, can easily be something in his four-and-twentieth year.

"You said just now," said Goethe, "that you could well understand how any one in his twentieth year could write pieces as good as those of Mérimée. I have nothing to oppose to this; and I am, on the whole, quite of your opinion that good productiveness is easier than good judgment in a youthful man. But, in Germany, one had better not, when so young as Mérimée, attempt to produce anything so mature as he has done in his pieces of _Clara Gazul_. It is true, Schiller was very young when he wrote his _Robbers_, his _Love and Intrigue_, his _Fiesco_; but, to speak the truth, all three pieces are rather the utterances of an extraordinary talent than signs of mature cultivation in the author. This, however, is not Schiller''s fault, but rather the result of the state of culture of his nation, and the great difficulty which we all experience in assisting ourselves on our solitary way.

"On the other hand, take up Béranger. He is the son of poor parents, the descendant of a poor tailor; at one time a poor printer''s apprentice, then placed in some office with a small salary; he has never been to a classical school or university; and yet his songs are so full of mature cultivation, so full of wit and the most refined irony, and there is such artistic perfection and masterly handling of the language that he is the admiration, not only of France, but of all civilized Europe.

"But imagine this same Béranger--instead of being born in Paris, and brought up in this metropolis of the world--the son of a poor tailor in Jena or Weimar, and let him commence his career, in an equally miserable manner, in such small places--then ask yourself what fruit would have been produced by this same tree grown in such a soil and in such an atmosphere.

"Therefore, my good friend, I repeat that, if a talent is to be speedily and happily developed, the great point is that a great deal of intellect and sound culture should be current in a nation.

Source: J. P. Eckermann, Conversations with Goethe, translated by John Oxenford (1850). Public domain. https://www.gutenberg.org/ebooks/11366', datetime('now', '-40 hours')),
	(15, 5, '"No man but a blockhead ever wrote, except for money"', 'Boswell asks Samuel Johnson in 1776 about a book on Italy. Do you agree with Johnson, or with Boswell?

When I expressed an earnest wish for his remarks on Italy, he said, ''I do not see that I could make a book upon Italy; yet I should be glad to get two hundred pounds, or five hundred pounds, by such a work.'' This shewed both that a journal of his Tour upon the Continent was not wholly out of his contemplation, and that he uniformly adhered to that strange opinion, which his indolent disposition made him utter: ''No man but a blockhead ever wrote, except for money.'' Numerous instances to refute this will occur to all who are versed in the history of literature.

Source: James Boswell, The Life of Samuel Johnson (1791). Public domain. https://www.gutenberg.org/ebooks/1564', datetime('now', '-54 hours'));

INSERT INTO post_categories (post_id, category_id) VALUES
	(1, (SELECT id FROM categories WHERE name = 'Literary Analysis')),
	(2, (SELECT id FROM categories WHERE name = 'Recommendations')),
	(3, (SELECT id FROM categories WHERE name = 'Literary Analysis')),
	(4, (SELECT id FROM categories WHERE name = 'Author Interviews')),
	(5, (SELECT id FROM categories WHERE name = 'Author Interviews')),
	(6, (SELECT id FROM categories WHERE name = 'Genres')),
	(7, (SELECT id FROM categories WHERE name = 'Character Studies')),
	(8, (SELECT id FROM categories WHERE name = 'Recommendations')),
	(8, (SELECT id FROM categories WHERE name = 'Books')),
	(9, (SELECT id FROM categories WHERE name = 'Author Interviews')),
	(10, (SELECT id FROM categories WHERE name = 'Author Interviews')),
	(11, (SELECT id FROM categories WHERE name = 'Author Interviews')),
	(12, (SELECT id FROM categories WHERE name = 'Author Interviews')),
	(13, (SELECT id FROM categories WHERE name = 'Author Interviews')),
	(14, (SELECT id FROM categories WHERE name = 'Author Interviews')),
	(15, (SELECT id FROM categories WHERE name = 'Author Interviews'));

INSERT INTO comments (id, user_id, post_id, content, created_at) VALUES
	(1, 2, 1, 'I think the ending is deliberately ambiguous. The author gives us enough evidence for both interpretations.', datetime('now', '-90 minutes')),
	(2, 3, 1, 'I interpreted it as freedom. The final scene mirrors the first chapter but with an important difference.', datetime('now', '-60 minutes')),
	(3, 5, 2, 'Try Umberto Eco''s other novels. Foucault''s Pendulum might be a good next choice.', datetime('now', '-4 hours')),
	(4, 7, 3, 'The Murder of Roger Ackroyd is an obvious classic example.', datetime('now', '-20 hours'));

INSERT INTO post_reactions (post_id, user_id, value) VALUES
	(1, 2, 1), (1, 3, 1), (1, 4, 1), (1, 5, 1), (1, 6, -1),
	(2, 1, 1), (2, 2, 1), (2, 5, 1),
	(3, 1, 1), (3, 2, 1), (3, 3, 1), (3, 4, 1), (3, 5, 1), (3, 7, -1),
	(4, 1, 1), (4, 2, 1), (4, 5, 1), (4, 6, 1), (4, 7, 1),
	(5, 1, 1), (5, 3, 1), (5, 4, 1),
	(6, 1, 1), (6, 2, 1), (6, 4, -1), (6, 6, 1),
	(7, 3, 1), (7, 5, 1),
	(8, 2, 1), (8, 3, -1), (8, 6, 1);

INSERT INTO comment_reactions (comment_id, user_id, value) VALUES
	(1, 1, 1), (1, 3, 1), (1, 4, 1),
	(2, 1, 1), (2, 2, 1), (2, 5, 1), (2, 7, 1), (2, 4, -1),
	(3, 4, 1), (3, 6, 1),
	(4, 1, 1), (4, 2, 1), (4, 3, 1), (4, 5, 1), (4, 6, 1);
