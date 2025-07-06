package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// Example models for demonstration
type Post struct {
	models.BaseModel
	Title    string `json:"title" gorm:"not null"`
	Content  string `json:"content" gorm:"type:text"`
	AuthorID string `json:"author_id" gorm:"type:char(26)"`

	// Relationships
	Author   models.User `json:"author,omitempty" gorm:"foreignKey:AuthorID"`
	Comments []Comment   `json:"comments,omitempty" gorm:"foreignKey:PostID"`
	Tags     []Tag       `json:"tags,omitempty" gorm:"many2many:post_tags;"`
	Images   []Image     `json:"images,omitempty" gorm:"polymorphic:Imageable;"`
}

func (Post) TableName() string {
	return "posts"
}

func (p *Post) InitializeRelationships() {
	if p.GetRelationshipManager() == nil {
		return
	}

	rm := p.GetRelationshipManager()

	// Belongs to relationship
	rm.BelongsTo("author", &models.User{}, "author_id")

	// Has many relationship
	rm.HasMany("comments", &Comment{}, "post_id")

	// Many-to-many relationship with pivot timestamps
	rm.BelongsToMany("tags", &Tag{}, "post_tags", "post_id", "tag_id").
		WithTimestamps()

	// Polymorphic has-many relationship
	rm.MorphMany("images", &Image{}, "imageable_type", "imageable_id")

	// Has-many with constraints (only approved comments)
	rm.HasMany("approved_comments", &Comment{}, "post_id").
		Where(func(qb *database.QueryBuilder) *database.QueryBuilder {
			return qb.Where("is_approved", "=", true)
		})
}

type Comment struct {
	models.BaseModel
	Content    string `json:"content" gorm:"type:text;not null"`
	PostID     string `json:"post_id" gorm:"type:char(26)"`
	AuthorID   string `json:"author_id" gorm:"type:char(26)"`
	IsApproved bool   `json:"is_approved" gorm:"default:false"`

	// Relationships
	Post   Post        `json:"post,omitempty" gorm:"foreignKey:PostID"`
	Author models.User `json:"author,omitempty" gorm:"foreignKey:AuthorID"`
}

func (Comment) TableName() string {
	return "comments"
}

func (c *Comment) InitializeRelationships() {
	if c.GetRelationshipManager() == nil {
		return
	}

	rm := c.GetRelationshipManager()

	// Belongs to relationships
	rm.BelongsTo("post", &Post{}, "post_id")
	rm.BelongsTo("author", &models.User{}, "author_id")
}

type Tag struct {
	models.BaseModel
	Name  string `json:"name" gorm:"unique;not null"`
	Color string `json:"color" gorm:"default:'#000000'"`

	// Relationships
	Posts []Post `json:"posts,omitempty" gorm:"many2many:post_tags;"`
}

func (Tag) TableName() string {
	return "tags"
}

func (t *Tag) InitializeRelationships() {
	if t.GetRelationshipManager() == nil {
		return
	}

	rm := t.GetRelationshipManager()

	// Many-to-many relationship
	rm.BelongsToMany("posts", &Post{}, "post_tags", "tag_id", "post_id").
		WithTimestamps()
}

type Image struct {
	models.BaseModel
	URL           string `json:"url" gorm:"not null"`
	Alt           string `json:"alt"`
	ImageableType string `json:"imageable_type" gorm:"index"`
	ImageableID   string `json:"imageable_id" gorm:"type:char(26);index"`
}

func (Image) TableName() string {
	return "images"
}

func (i *Image) InitializeRelationships() {
	if i.GetRelationshipManager() == nil {
		return
	}

	rm := i.GetRelationshipManager()

	// Polymorphic belongs-to relationship
	rm.MorphTo("imageable", "imageable_type", "imageable_id")
}

// Profile demonstrates has-one relationship
type Profile struct {
	models.BaseModel
	UserID   string `json:"user_id" gorm:"type:char(26);unique"`
	Bio      string `json:"bio" gorm:"type:text"`
	Website  string `json:"website"`
	Location string `json:"location"`

	// Relationships
	User models.User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

func (Profile) TableName() string {
	return "profiles"
}

func (p *Profile) InitializeRelationships() {
	if p.GetRelationshipManager() == nil {
		return
	}

	rm := p.GetRelationshipManager()

	// Belongs to relationship
	rm.BelongsTo("user", &models.User{}, "user_id")
}

// Country and City demonstrate has-many-through relationship
type Country struct {
	models.BaseModel
	Name   string `json:"name" gorm:"unique;not null"`
	Code   string `json:"code" gorm:"unique;not null"`
	Cities []City `json:"cities,omitempty" gorm:"foreignKey:CountryID"`
}

func (Country) TableName() string {
	return "countries"
}

func (c *Country) InitializeRelationships() {
	if c.GetRelationshipManager() == nil {
		return
	}

	rm := c.GetRelationshipManager()

	// Has many relationship
	rm.HasMany("cities", &City{}, "country_id")

	// Has-many-through relationship (users through cities)
	rm.HasManyThrough("users", &models.User{}, &City{}, "country_id", "city_id")
}

type City struct {
	models.BaseModel
	Name      string        `json:"name" gorm:"not null"`
	CountryID string        `json:"country_id" gorm:"type:char(26)"`
	Users     []models.User `json:"users,omitempty" gorm:"foreignKey:CityID"`

	// Relationships
	Country Country `json:"country,omitempty" gorm:"foreignKey:CountryID"`
}

func (City) TableName() string {
	return "cities"
}

func (c *City) InitializeRelationships() {
	if c.GetRelationshipManager() == nil {
		return
	}

	rm := c.GetRelationshipManager()

	// Belongs to relationship
	rm.BelongsTo("country", &Country{}, "country_id")

	// Has many relationship
	rm.HasMany("users", &models.User{}, "city_id")
}

func main() {
	// Initialize database connection
	db, err := gorm.Open(postgres.Open("host=localhost user=postgres password=Your_Strong_P455word dbname=golaravel port=5432 sslmode=disable"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto-migrate tables
	err = db.AutoMigrate(&Post{}, &Comment{}, &Tag{}, &Image{}, &Profile{}, &Country{}, &City{})
	if err != nil {
		log.Fatal("Failed to migrate tables:", err)
	}

	// Create pivot tables
	err = db.Exec(`
		CREATE TABLE IF NOT EXISTS post_tags (
			post_id CHAR(26) NOT NULL,
			tag_id CHAR(26) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (post_id, tag_id)
		)
	`).Error
	if err != nil {
		log.Fatal("Failed to create post_tags table:", err)
	}

	// Examples of using the relationship system
	fmt.Println("=== Eloquent-like Relationship System Examples ===")

	// Example 1: Creating models with relationships
	fmt.Println("\n1. Creating models with relationships...")

	// Create a user
	user := &models.User{
		Name:  "John Doe",
		Email: "john@example.com",
	}
	user.InitializeEloquent(db)
	user.InitializeRelationships()

	if err := db.Create(user).Error; err != nil {
		log.Printf("Error creating user: %v", err)
	}

	// Create a post
	post := &Post{
		Title:    "My First Post",
		Content:  "This is the content of my first post.",
		AuthorID: user.ID,
	}
	post.InitializeEloquent(db)
	post.InitializeRelationships()

	if err := db.Create(post).Error; err != nil {
		log.Printf("Error creating post: %v", err)
	}

	// Create tags
	tag1 := &Tag{Name: "Technology", Color: "#FF0000"}
	tag1.InitializeEloquent(db)
	tag1.InitializeRelationships()

	tag2 := &Tag{Name: "Programming", Color: "#00FF00"}
	tag2.InitializeEloquent(db)
	tag2.InitializeRelationships()

	if err := db.Create(&[]*Tag{tag1, tag2}).Error; err != nil {
		log.Printf("Error creating tags: %v", err)
	}

	// Example 2: Attaching many-to-many relationships
	fmt.Println("\n2. Attaching many-to-many relationships...")

	// Attach tags to post
	if err := post.Attach("tags", tag1.ID); err != nil {
		log.Printf("Error attaching tag1: %v", err)
	} else {
		fmt.Printf("Attached tag '%s' to post '%s'\n", tag1.Name, post.Title)
	}

	if err := post.Attach("tags", tag2.ID); err != nil {
		log.Printf("Error attaching tag2: %v", err)
	} else {
		fmt.Printf("Attached tag '%s' to post '%s'\n", tag2.Name, post.Title)
	}

	// Example 3: Loading relationships
	fmt.Println("\n3. Loading relationships...")

	// Load post with author
	var loadedPost Post
	if err := db.First(&loadedPost, "id = ?", post.ID).Error; err != nil {
		log.Printf("Error loading post: %v", err)
	} else {
		loadedPost.InitializeEloquent(db)
		loadedPost.InitializeRelationships()

		// Load the author relationship
		var author models.User
		if err := loadedPost.Load("author", &author); err != nil {
			log.Printf("Error loading author: %v", err)
		} else {
			fmt.Printf("Post '%s' by %s (%s)\n", loadedPost.Title, author.Name, author.Email)
		}
	}

	// Example 4: Creating comments
	fmt.Println("\n4. Creating comments...")

	comment1 := &Comment{
		Content:    "Great post!",
		PostID:     post.ID,
		AuthorID:   user.ID,
		IsApproved: true,
	}
	comment1.InitializeEloquent(db)
	comment1.InitializeRelationships()

	comment2 := &Comment{
		Content:    "Thanks for sharing!",
		PostID:     post.ID,
		AuthorID:   user.ID,
		IsApproved: false,
	}
	comment2.InitializeEloquent(db)
	comment2.InitializeRelationships()

	if err := db.Create(&[]*Comment{comment1, comment2}).Error; err != nil {
		log.Printf("Error creating comments: %v", err)
	}

	// Example 5: Loading has-many relationships with constraints
	fmt.Println("\n5. Loading has-many relationships with constraints...")

	// Load approved comments only
	var approvedComments []Comment
	if err := post.Load("approved_comments", &approvedComments); err != nil {
		log.Printf("Error loading approved comments: %v", err)
	} else {
		fmt.Printf("Post has %d approved comments\n", len(approvedComments))
		for _, comment := range approvedComments {
			fmt.Printf("  - %s (approved: %v)\n", comment.Content, comment.IsApproved)
		}
	}

	// Example 6: Polymorphic relationships
	fmt.Println("\n6. Polymorphic relationships...")

	// Create images for the post
	image1 := &Image{
		URL:           "https://example.com/image1.jpg",
		Alt:           "Post image 1",
		ImageableType: "Post",
		ImageableID:   post.ID,
	}
	image1.InitializeEloquent(db)
	image1.InitializeRelationships()

	if err := db.Create(image1).Error; err != nil {
		log.Printf("Error creating image: %v", err)
	}

	// Load images for the post
	var images []Image
	if err := post.Load("images", &images); err != nil {
		log.Printf("Error loading images: %v", err)
	} else {
		fmt.Printf("Post has %d images\n", len(images))
		for _, image := range images {
			fmt.Printf("  - %s (%s)\n", image.URL, image.Alt)
		}
	}

	// Example 7: Sync relationships
	fmt.Println("\n7. Sync relationships...")

	// Create a new tag
	tag3 := &Tag{Name: "Tutorial", Color: "#0000FF"}
	tag3.InitializeEloquent(db)
	tag3.InitializeRelationships()

	if err := db.Create(tag3).Error; err != nil {
		log.Printf("Error creating tag3: %v", err)
	}

	// Sync tags (this will replace existing tags with new ones)
	if err := post.Sync("tags", []interface{}{tag1.ID, tag3.ID}); err != nil {
		log.Printf("Error syncing tags: %v", err)
	} else {
		fmt.Printf("Synced post tags to: %s, %s\n", tag1.Name, tag3.Name)
	}

	// Example 8: Toggle relationships
	fmt.Println("\n8. Toggle relationships...")

	// Toggle tag2 (should add it since it was removed during sync)
	if err := post.Toggle("tags", []interface{}{tag2.ID}); err != nil {
		log.Printf("Error toggling tag: %v", err)
	} else {
		fmt.Printf("Toggled tag '%s' for post\n", tag2.Name)
	}

	// Example 9: Has-one relationship
	fmt.Println("\n9. Has-one relationship...")

	// Add has-one relationship to User model (this would normally be in the User model)
	user.InitializeEloquent(db)
	if user.GetRelationshipManager() != nil {
		user.GetRelationshipManager().HasOne("profile", &Profile{}, "user_id")
	}

	// Create profile
	profile := &Profile{
		UserID:   user.ID,
		Bio:      "Software developer passionate about Go and Laravel.",
		Website:  "https://johndoe.dev",
		Location: "San Francisco, CA",
	}
	profile.InitializeEloquent(db)
	profile.InitializeRelationships()

	if err := db.Create(profile).Error; err != nil {
		log.Printf("Error creating profile: %v", err)
	}

	// Load user profile
	var userProfile Profile
	if err := user.Load("profile", &userProfile); err != nil {
		log.Printf("Error loading profile: %v", err)
	} else {
		fmt.Printf("User profile: %s - %s\n", userProfile.Bio, userProfile.Website)
	}

	// Example 10: Query builder with relationships
	fmt.Println("\n10. Query builder with relationships...")

	// Find posts with their authors and approved comments
	var postsWithData []Post
	query := database.NewQueryBuilder(db, &Post{}).
		With("author", "approved_comments").
		Where("created_at", ">", time.Now().AddDate(0, 0, -7)). // Posts from last week
		OrderBy("created_at", "DESC").
		Limit(10)

	if err := query.Get(&postsWithData); err != nil {
		log.Printf("Error loading posts with data: %v", err)
	} else {
		fmt.Printf("Found %d recent posts\n", len(postsWithData))
	}

	fmt.Println("\n=== Relationship System Examples Complete ===")
}

// Helper functions for demonstration

func createSampleData(db *gorm.DB) {
	// Create sample users
	users := []*models.User{
		{Name: "Alice Smith", Email: "alice@example.com"},
		{Name: "Bob Johnson", Email: "bob@example.com"},
		{Name: "Carol Williams", Email: "carol@example.com"},
	}

	for _, user := range users {
		user.InitializeEloquent(db)
		user.InitializeRelationships()
	}

	if err := db.Create(&users).Error; err != nil {
		log.Printf("Error creating sample users: %v", err)
		return
	}

	// Create sample posts
	posts := []*Post{
		{Title: "Getting Started with Go", Content: "Go is a great language...", AuthorID: users[0].ID},
		{Title: "Laravel Best Practices", Content: "Here are some tips...", AuthorID: users[1].ID},
		{Title: "Database Relationships", Content: "Understanding relationships...", AuthorID: users[2].ID},
	}

	for _, post := range posts {
		post.InitializeEloquent(db)
		post.InitializeRelationships()
	}

	if err := db.Create(&posts).Error; err != nil {
		log.Printf("Error creating sample posts: %v", err)
		return
	}

	// Create sample tags
	tags := []*Tag{
		{Name: "Go", Color: "#00ADD8"},
		{Name: "Laravel", Color: "#FF2D20"},
		{Name: "Database", Color: "#336791"},
		{Name: "Tutorial", Color: "#28A745"},
	}

	for _, tag := range tags {
		tag.InitializeEloquent(db)
		tag.InitializeRelationships()
	}

	if err := db.Create(&tags).Error; err != nil {
		log.Printf("Error creating sample tags: %v", err)
		return
	}

	// Attach tags to posts
	for i, post := range posts {
		// Attach 2-3 tags to each post
		for j := 0; j < 3 && j < len(tags); j++ {
			if (i+j)%2 == 0 { // Vary which tags are attached
				if err := post.Attach("tags", tags[j].ID); err != nil {
					log.Printf("Error attaching tag to post: %v", err)
				}
			}
		}
	}

	fmt.Println("Sample data created successfully!")
}
