package entity

import (
	"math/rand/v2"
	"strings"
)

const usernameSeparator = "-"

var (
	usernameAdjectives = []string{
		"amber", "bold", "brave", "breezy", "calm", "cheery", "chirpy", "clever",
		"cosy", "dapper", "dusty", "eager", "feisty", "fierce", "frosty", "gentle",
		"glossy", "golden", "hazy", "humble", "jaunty", "jolly", "keen", "lively",
		"lucky", "mellow", "merry", "mild", "nimble", "noble", "peppy", "plucky",
		"proud", "quiet", "quirky", "rapid", "rosy", "rustic", "shy", "silent",
		"sleepy", "sly", "smooth", "snug", "sparkly", "spry", "stormy", "sturdy",
		"sunlit", "sunny", "swift", "tawny", "tender", "tidy", "upbeat", "velvet",
		"vivid", "wily", "wistful", "witty", "woolly", "zany", "zesty", "zippy",
	}
	usernameActions = []string{
		"bouncing", "bounding", "chirping", "climbing", "coasting", "dancing",
		"dashing", "doodling", "dreaming", "drifting", "floating", "giggling",
		"gliding", "grinning", "hopping", "howling", "humming", "jumping",
		"laughing", "leaping", "marching", "napping", "nodding", "paddling",
		"padding", "playing", "pouncing", "prancing", "reading", "roaming",
		"running", "sailing", "shuffling", "sighing", "singing", "sketching",
		"skipping", "sleeping", "smiling", "sneaking", "snoozing", "soaring",
		"spinning", "sprinting", "strutting", "swimming", "trotting", "tumbling",
		"twirling", "waddling", "waltzing", "wandering", "whirling", "yawning",
		"zooming",
	}
	usernameAnimals = []string{
		"alpaca", "antelope", "armadillo", "axolotl", "badger", "beaver", "bison",
		"buffalo", "caribou", "cheetah", "chipmunk", "dingo", "dormouse", "egret",
		"falcon", "ferret", "gazelle", "gecko", "gibbon", "giraffe", "gopher",
		"grouse", "hamster", "hedgehog", "heron", "ibex", "iguana", "impala",
		"jackal", "jackdaw", "jaguar", "kangaroo", "kestrel", "koala", "lemur",
		"lizard", "lynx", "magpie", "mallard", "marten", "meerkat", "mongoose",
		"moose", "muskrat", "narwhal", "newt", "numbat", "ocelot", "opossum",
		"osprey", "ostrich", "otter", "panda", "pangolin", "parakeet", "peacock",
		"pelican", "pheasant", "platypus", "polecat", "porpoise", "puffin",
		"python", "quail", "quokka", "rabbit", "raccoon", "raven", "reindeer",
		"salmon", "seal", "sparrow", "squirrel", "starling", "stoat", "swallow",
		"tapir", "tortoise", "toucan", "turtle", "urchin", "vulture", "wallaby",
		"walrus", "warbler", "weasel", "wolverine", "wombat", "yak", "zebra",
	}
)

func NewUsername() string {
	return strings.Join([]string{
		usernameAdjectives[rand.IntN(len(usernameAdjectives))],
		usernameActions[rand.IntN(len(usernameActions))],
		usernameAnimals[rand.IntN(len(usernameAnimals))],
	}, usernameSeparator)
}
