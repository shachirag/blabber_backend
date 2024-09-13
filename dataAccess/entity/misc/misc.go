package miscEntity

type TaskTopicsMiscEntity struct {
	Id         string       `bson:"_id"`
	TaskTopics []TaskTopics `bson:"taskTopics"`
}

type TaskTopics struct {
	Name string `bson:"name"`
	Icon string `bson:"icon"`
}

type VocabulriesMiscEntity struct {
	Id          string   `bson:"_id"`
	Vocabulries []string `bson:"vocabulary"`
}

type ClassIconsMiscEntity struct {
	Id         string   `bson:"_id"`
	ClassIcons []string `bson:"classIcons"`
}
