package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
)

// DynamoDBCache implements cache using AWS DynamoDB
type DynamoDBCache struct {
	client   *dynamodb.DynamoDB
	table    string
	prefix   string
	ttl      time.Duration
	region   string
	endpoint string
}

// DynamoDBConfig represents DynamoDB cache configuration
type DynamoDBConfig struct {
	Region    string `json:"region"`
	Table     string `json:"table"`
	Endpoint  string `json:"endpoint,omitempty"` // For local DynamoDB
	AccessKey string `json:"access_key,omitempty"`
	SecretKey string `json:"secret_key,omitempty"`
}

// DynamoDBCacheItem represents a cache item in DynamoDB
type DynamoDBCacheItem struct {
	Key       string `json:"key" dynamodbav:"key"`
	Value     string `json:"value" dynamodbav:"value"`
	ExpiresAt int64  `json:"expires_at" dynamodbav:"expires_at"`
	CreatedAt int64  `json:"created_at" dynamodbav:"created_at"`
	TTL       int64  `json:"ttl" dynamodbav:"ttl"` // DynamoDB TTL attribute
}

// NewDynamoDBCache creates a new DynamoDB cache instance
func NewDynamoDBCache(config DynamoDBConfig, prefix string, defaultTTL time.Duration) (*DynamoDBCache, error) {
	// Create AWS session
	sess, err := session.NewSession(&aws.Config{
		Region:   aws.String(config.Region),
		Endpoint: aws.String(config.Endpoint),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create AWS session: %w", err)
	}

	client := dynamodb.New(sess)

	cache := &DynamoDBCache{
		client:   client,
		table:    config.Table,
		prefix:   prefix,
		ttl:      defaultTTL,
		region:   config.Region,
		endpoint: config.Endpoint,
	}

	// Ensure table exists
	if err := cache.ensureTable(); err != nil {
		return nil, fmt.Errorf("failed to ensure table exists: %w", err)
	}

	return cache, nil
}

// ensureTable creates the DynamoDB table if it doesn't exist
func (c *DynamoDBCache) ensureTable() error {
	// Check if table exists
	_, err := c.client.DescribeTable(&dynamodb.DescribeTableInput{
		TableName: aws.String(c.table),
	})

	if err != nil {
		// Table doesn't exist, create it
		createInput := &dynamodb.CreateTableInput{
			TableName: aws.String(c.table),
			KeySchema: []*dynamodb.KeySchemaElement{
				{
					AttributeName: aws.String("key"),
					KeyType:       aws.String("HASH"),
				},
			},
			AttributeDefinitions: []*dynamodb.AttributeDefinition{
				{
					AttributeName: aws.String("key"),
					AttributeType: aws.String("S"),
				},
			},
			BillingMode: aws.String("PAY_PER_REQUEST"),
		}

		_, err := c.client.CreateTable(createInput)
		if err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}

		// Wait for table to be active
		return c.client.WaitUntilTableExists(&dynamodb.DescribeTableInput{
			TableName: aws.String(c.table),
		})
	}

	return nil
}

// buildKey builds a cache key with prefix
func (c *DynamoDBCache) buildKey(key string) string {
	if c.prefix != "" {
		return fmt.Sprintf("%s:%s", c.prefix, key)
	}
	return key
}

// Get retrieves a value from the cache
func (c *DynamoDBCache) Get(ctx context.Context, key string) (interface{}, error) {
	fullKey := c.buildKey(key)

	input := &dynamodb.GetItemInput{
		TableName: aws.String(c.table),
		Key: map[string]*dynamodb.AttributeValue{
			"key": {
				S: aws.String(fullKey),
			},
		},
	}

	result, err := c.client.GetItemWithContext(ctx, input)
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		return nil, fmt.Errorf("key not found")
	}

	var item DynamoDBCacheItem
	if err := dynamodbattribute.UnmarshalMap(result.Item, &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal item: %w", err)
	}

	// Check if expired
	if item.ExpiresAt > 0 && time.Now().Unix() > item.ExpiresAt {
		// Delete expired item
		c.Delete(ctx, key)
		return nil, fmt.Errorf("key not found")
	}

	// Try to unmarshal as JSON
	var value interface{}
	if err := json.Unmarshal([]byte(item.Value), &value); err != nil {
		// If JSON unmarshal fails, return as string
		return item.Value, nil
	}

	return value, nil
}

// Set stores a value in the cache with TTL
func (c *DynamoDBCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	fullKey := c.buildKey(key)

	// Use default TTL if not specified
	if ttl == 0 {
		ttl = c.ttl
	}

	// Marshal value to JSON
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	now := time.Now()
	item := DynamoDBCacheItem{
		Key:       fullKey,
		Value:     string(data),
		CreatedAt: now.Unix(),
	}

	if ttl > 0 {
		expiresAt := now.Add(ttl)
		item.ExpiresAt = expiresAt.Unix()
		item.TTL = expiresAt.Unix() // DynamoDB TTL
	}

	av, err := dynamodbattribute.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("failed to marshal item: %w", err)
	}

	input := &dynamodb.PutItemInput{
		TableName: aws.String(c.table),
		Item:      av,
	}

	_, err = c.client.PutItemWithContext(ctx, input)
	return err
}

// Delete removes a value from the cache
func (c *DynamoDBCache) Delete(ctx context.Context, key string) error {
	fullKey := c.buildKey(key)

	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(c.table),
		Key: map[string]*dynamodb.AttributeValue{
			"key": {
				S: aws.String(fullKey),
			},
		},
	}

	_, err := c.client.DeleteItemWithContext(ctx, input)
	return err
}

// Clear removes all values from the cache
func (c *DynamoDBCache) Clear(ctx context.Context) error {
	// DynamoDB doesn't support prefix-based deletion easily
	// We need to scan and delete items
	input := &dynamodb.ScanInput{
		TableName: aws.String(c.table),
	}

	if c.prefix != "" {
		input.FilterExpression = aws.String("begins_with(#key, :prefix)")
		input.ExpressionAttributeNames = map[string]*string{
			"#key": aws.String("key"),
		}
		input.ExpressionAttributeValues = map[string]*dynamodb.AttributeValue{
			":prefix": {
				S: aws.String(c.prefix + ":"),
			},
		}
	}

	for {
		result, err := c.client.ScanWithContext(ctx, input)
		if err != nil {
			return err
		}

		// Delete items in batches
		if len(result.Items) > 0 {
			writeRequests := make([]*dynamodb.WriteRequest, 0, len(result.Items))

			for _, item := range result.Items {
				if keyAttr, exists := item["key"]; exists && keyAttr.S != nil {
					writeRequests = append(writeRequests, &dynamodb.WriteRequest{
						DeleteRequest: &dynamodb.DeleteRequest{
							Key: map[string]*dynamodb.AttributeValue{
								"key": keyAttr,
							},
						},
					})
				}
			}

			// Batch write (delete) items
			if len(writeRequests) > 0 {
				batchInput := &dynamodb.BatchWriteItemInput{
					RequestItems: map[string][]*dynamodb.WriteRequest{
						c.table: writeRequests,
					},
				}

				_, err := c.client.BatchWriteItemWithContext(ctx, batchInput)
				if err != nil {
					return err
				}
			}
		}

		// Check if there are more items
		if result.LastEvaluatedKey == nil {
			break
		}

		input.ExclusiveStartKey = result.LastEvaluatedKey
	}

	return nil
}

// Has checks if a key exists in the cache
func (c *DynamoDBCache) Has(ctx context.Context, key string) bool {
	_, err := c.Get(ctx, key)
	return err == nil
}

// Remember gets or sets a value using a callback
func (c *DynamoDBCache) Remember(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
	// Try to get existing value
	if value, err := c.Get(ctx, key); err == nil {
		return value, nil
	}

	// Call callback to get new value
	value, err := callback()
	if err != nil {
		return nil, err
	}

	// Store the new value
	if err := c.Set(ctx, key, value, ttl); err != nil {
		return nil, err
	}

	return value, nil
}

// Forever stores a value without expiration
func (c *DynamoDBCache) Forever(ctx context.Context, key string, value interface{}) error {
	return c.Set(ctx, key, value, 0)
}

// Forget removes a value from the cache (alias for Delete)
func (c *DynamoDBCache) Forget(ctx context.Context, key string) error {
	return c.Delete(ctx, key)
}

// Flush removes all values from the cache (alias for Clear)
func (c *DynamoDBCache) Flush(ctx context.Context) error {
	return c.Clear(ctx)
}

// Increment increments a numeric value
func (c *DynamoDBCache) Increment(ctx context.Context, key string, value int64) (int64, error) {
	fullKey := c.buildKey(key)

	input := &dynamodb.UpdateItemInput{
		TableName: aws.String(c.table),
		Key: map[string]*dynamodb.AttributeValue{
			"key": {
				S: aws.String(fullKey),
			},
		},
		UpdateExpression: aws.String("ADD #val :inc"),
		ExpressionAttributeNames: map[string]*string{
			"#val": aws.String("value"),
		},
		ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
			":inc": {
				N: aws.String(strconv.FormatInt(value, 10)),
			},
		},
		ReturnValues: aws.String("ALL_NEW"),
	}

	result, err := c.client.UpdateItemWithContext(ctx, input)
	if err != nil {
		return 0, err
	}

	if valueAttr, exists := result.Attributes["value"]; exists && valueAttr.N != nil {
		newValue, err := strconv.ParseInt(*valueAttr.N, 10, 64)
		if err != nil {
			return 0, err
		}
		return newValue, nil
	}

	return 0, fmt.Errorf("failed to get new value")
}

// Decrement decrements a numeric value
func (c *DynamoDBCache) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	return c.Increment(ctx, key, -value)
}

// Many retrieves multiple values
func (c *DynamoDBCache) Many(ctx context.Context, keys []string) (map[string]interface{}, error) {
	if len(keys) == 0 {
		return make(map[string]interface{}), nil
	}

	result := make(map[string]interface{})

	// DynamoDB BatchGetItem has a limit of 100 items
	batchSize := 100
	for i := 0; i < len(keys); i += batchSize {
		end := i + batchSize
		if end > len(keys) {
			end = len(keys)
		}

		batchKeys := keys[i:end]
		batchResult, err := c.getBatch(ctx, batchKeys)
		if err != nil {
			return nil, err
		}

		for k, v := range batchResult {
			result[k] = v
		}
	}

	return result, nil
}

// getBatch retrieves a batch of keys
func (c *DynamoDBCache) getBatch(ctx context.Context, keys []string) (map[string]interface{}, error) {
	keysAndAttrs := make(map[string]*dynamodb.KeysAndAttributes)

	keyAttrs := make([]map[string]*dynamodb.AttributeValue, len(keys))
	for i, key := range keys {
		fullKey := c.buildKey(key)
		keyAttrs[i] = map[string]*dynamodb.AttributeValue{
			"key": {
				S: aws.String(fullKey),
			},
		}
	}

	keysAndAttrs[c.table] = &dynamodb.KeysAndAttributes{
		Keys: keyAttrs,
	}

	input := &dynamodb.BatchGetItemInput{
		RequestItems: keysAndAttrs,
	}

	result, err := c.client.BatchGetItemWithContext(ctx, input)
	if err != nil {
		return nil, err
	}

	output := make(map[string]interface{})

	if items, exists := result.Responses[c.table]; exists {
		for _, item := range items {
			var cacheItem DynamoDBCacheItem
			if err := dynamodbattribute.UnmarshalMap(item, &cacheItem); err != nil {
				continue
			}

			// Check if expired
			if cacheItem.ExpiresAt > 0 && time.Now().Unix() > cacheItem.ExpiresAt {
				continue
			}

			// Find original key
			var originalKey string
			for _, key := range keys {
				if c.buildKey(key) == cacheItem.Key {
					originalKey = key
					break
				}
			}

			if originalKey != "" {
				// Try to unmarshal as JSON
				var value interface{}
				if err := json.Unmarshal([]byte(cacheItem.Value), &value); err != nil {
					value = cacheItem.Value
				}
				output[originalKey] = value
			}
		}
	}

	return output, nil
}

// PutMany stores multiple values
func (c *DynamoDBCache) PutMany(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	if len(items) == 0 {
		return nil
	}

	// DynamoDB BatchWriteItem has a limit of 25 items
	batchSize := 25
	for i := 0; i < len(items); {
		batchItems := make(map[string]interface{})
		count := 0

		// Create batch
		for key, value := range items {
			if count >= batchSize {
				break
			}
			batchItems[key] = value
			delete(items, key)
			count++
		}

		// Process batch
		if err := c.putBatch(ctx, batchItems, ttl); err != nil {
			return err
		}

		i += count
	}

	return nil
}

// putBatch stores a batch of items
func (c *DynamoDBCache) putBatch(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	writeRequests := make([]*dynamodb.WriteRequest, 0, len(items))

	now := time.Now()
	for key, value := range items {
		fullKey := c.buildKey(key)

		data, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal value for key %s: %w", key, err)
		}

		item := DynamoDBCacheItem{
			Key:       fullKey,
			Value:     string(data),
			CreatedAt: now.Unix(),
		}

		if ttl > 0 {
			expiresAt := now.Add(ttl)
			item.ExpiresAt = expiresAt.Unix()
			item.TTL = expiresAt.Unix()
		}

		av, err := dynamodbattribute.MarshalMap(item)
		if err != nil {
			return fmt.Errorf("failed to marshal item for key %s: %w", key, err)
		}

		writeRequests = append(writeRequests, &dynamodb.WriteRequest{
			PutRequest: &dynamodb.PutRequest{
				Item: av,
			},
		})
	}

	input := &dynamodb.BatchWriteItemInput{
		RequestItems: map[string][]*dynamodb.WriteRequest{
			c.table: writeRequests,
		},
	}

	_, err := c.client.BatchWriteItemWithContext(ctx, input)
	return err
}

// Tags returns a tagged cache instance
func (c *DynamoDBCache) Tags(tags ...string) TaggedCache {
	return &TaggedDynamoDBCache{
		cache: c,
		tags:  tags,
	}
}

// TaggedDynamoDBCache implements tagged cache for DynamoDB
type TaggedDynamoDBCache struct {
	cache *DynamoDBCache
	tags  []string
}

// buildTaggedKey builds a tagged cache key
func (t *TaggedDynamoDBCache) buildTaggedKey(key string) string {
	tagPrefix := strings.Join(t.tags, ":")
	return fmt.Sprintf("tag:%s:%s", tagPrefix, key)
}

// Get retrieves a value from the tagged cache
func (t *TaggedDynamoDBCache) Get(ctx context.Context, key string) (interface{}, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Get(ctx, taggedKey)
}

// Set stores a value in the tagged cache
func (t *TaggedDynamoDBCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Set(ctx, taggedKey, value, ttl)
}

// Delete removes a value from the tagged cache
func (t *TaggedDynamoDBCache) Delete(ctx context.Context, key string) error {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Delete(ctx, taggedKey)
}

// Clear removes all values from the tagged cache
func (t *TaggedDynamoDBCache) Clear(ctx context.Context) error {
	return t.FlushTags(ctx, t.tags...)
}

// Has checks if a key exists in the tagged cache
func (t *TaggedDynamoDBCache) Has(ctx context.Context, key string) bool {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Has(ctx, taggedKey)
}

// Remember gets or sets a value using a callback
func (t *TaggedDynamoDBCache) Remember(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
	// Try to get existing value
	if value, err := t.Get(ctx, key); err == nil {
		return value, nil
	}

	// Call callback to get new value
	value, err := callback()
	if err != nil {
		return nil, err
	}

	// Store the new value
	if err := t.Set(ctx, key, value, ttl); err != nil {
		return nil, err
	}

	return value, nil
}

// Forever stores a value without expiration
func (t *TaggedDynamoDBCache) Forever(ctx context.Context, key string, value interface{}) error {
	return t.Set(ctx, key, value, 0)
}

// Forget removes a value from the tagged cache
func (t *TaggedDynamoDBCache) Forget(ctx context.Context, key string) error {
	return t.Delete(ctx, key)
}

// Flush removes all values from the tagged cache
func (t *TaggedDynamoDBCache) Flush(ctx context.Context) error {
	return t.Clear(ctx)
}

// Increment increments a numeric value
func (t *TaggedDynamoDBCache) Increment(ctx context.Context, key string, value int64) (int64, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Increment(ctx, taggedKey, value)
}

// Decrement decrements a numeric value
func (t *TaggedDynamoDBCache) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Decrement(ctx, taggedKey, value)
}

// Many retrieves multiple values
func (t *TaggedDynamoDBCache) Many(ctx context.Context, keys []string) (map[string]interface{}, error) {
	taggedKeys := make([]string, len(keys))
	for i, key := range keys {
		taggedKeys[i] = t.buildTaggedKey(key)
	}

	values, err := t.cache.Many(ctx, taggedKeys)
	if err != nil {
		return nil, err
	}

	// Map back to original keys
	result := make(map[string]interface{})
	for i, key := range keys {
		taggedKey := taggedKeys[i]
		if value, exists := values[taggedKey]; exists {
			result[key] = value
		}
	}

	return result, nil
}

// PutMany stores multiple values
func (t *TaggedDynamoDBCache) PutMany(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	taggedItems := make(map[string]interface{})
	for key, value := range items {
		taggedKey := t.buildTaggedKey(key)
		taggedItems[taggedKey] = value
	}

	return t.cache.PutMany(ctx, taggedItems, ttl)
}

// Tags returns a tagged cache instance with additional tags
func (t *TaggedDynamoDBCache) Tags(tags ...string) TaggedCache {
	allTags := append(t.tags, tags...)
	return &TaggedDynamoDBCache{
		cache: t.cache,
		tags:  allTags,
	}
}

// FlushTags removes all values with the given tags
func (t *TaggedDynamoDBCache) FlushTags(ctx context.Context, tags ...string) error {
	for _, tag := range tags {
		// Scan for items with this tag prefix
		input := &dynamodb.ScanInput{
			TableName:        aws.String(t.cache.table),
			FilterExpression: aws.String("begins_with(#key, :tag_prefix)"),
			ExpressionAttributeNames: map[string]*string{
				"#key": aws.String("key"),
			},
			ExpressionAttributeValues: map[string]*dynamodb.AttributeValue{
				":tag_prefix": {
					S: aws.String(fmt.Sprintf("tag:%s:", tag)),
				},
			},
		}

		for {
			result, err := t.cache.client.ScanWithContext(ctx, input)
			if err != nil {
				return err
			}

			// Delete items in batches
			if len(result.Items) > 0 {
				writeRequests := make([]*dynamodb.WriteRequest, 0, len(result.Items))

				for _, item := range result.Items {
					if keyAttr, exists := item["key"]; exists && keyAttr.S != nil {
						writeRequests = append(writeRequests, &dynamodb.WriteRequest{
							DeleteRequest: &dynamodb.DeleteRequest{
								Key: map[string]*dynamodb.AttributeValue{
									"key": keyAttr,
								},
							},
						})
					}
				}

				// Batch delete items
				if len(writeRequests) > 0 {
					batchInput := &dynamodb.BatchWriteItemInput{
						RequestItems: map[string][]*dynamodb.WriteRequest{
							t.cache.table: writeRequests,
						},
					}

					_, err := t.cache.client.BatchWriteItemWithContext(ctx, batchInput)
					if err != nil {
						return err
					}
				}
			}

			// Check if there are more items
			if result.LastEvaluatedKey == nil {
				break
			}

			input.ExclusiveStartKey = result.LastEvaluatedKey
		}
	}

	return nil
}

// Add stores a value only if the key doesn't exist
func (t *TaggedDynamoDBCache) Add(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Add(ctx, taggedKey, value, ttl)
}

// Pull retrieves and removes a value from the cache
func (t *TaggedDynamoDBCache) Pull(ctx context.Context, key string) (interface{}, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Pull(ctx, taggedKey)
}

// Put stores a value in the cache (alias for Set)
func (t *TaggedDynamoDBCache) Put(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return t.Set(ctx, key, value, ttl)
}

// RememberForever gets or sets a value using a callback without expiration
func (t *TaggedDynamoDBCache) RememberForever(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error) {
	return t.Remember(ctx, key, 0, callback)
}

// Missing checks if a key is missing from the cache
func (t *TaggedDynamoDBCache) Missing(ctx context.Context, key string) bool {
	return !t.Has(ctx, key)
}

// GetOrSet gets a value or sets it if missing
func (t *TaggedDynamoDBCache) GetOrSet(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error) {
	// Try to get existing value
	if existingValue, err := t.Get(ctx, key); err == nil {
		return existingValue, nil
	}

	// Set the new value
	if err := t.Set(ctx, key, value, ttl); err != nil {
		return nil, err
	}

	return value, nil
}

// Lock creates a cache lock
func (t *TaggedDynamoDBCache) Lock(ctx context.Context, key string, ttl time.Duration) (Lock, error) {
	lockKey := "lock:" + key
	owner := fmt.Sprintf("tagged_dynamodb_cache_%d", time.Now().UnixNano())
	return NewCacheLock(t, lockKey, owner, ttl), nil
}

// GetStats returns cache statistics
func (t *TaggedDynamoDBCache) GetStats() map[string]interface{} {
	stats := t.cache.GetStats()
	stats["tags"] = t.tags
	return stats
}

// GetPrefix returns the cache prefix
func (t *TaggedDynamoDBCache) GetPrefix() string {
	return t.cache.prefix
}

// GetTags returns the current tags
func (t *TaggedDynamoDBCache) GetTags() []string {
	return t.tags
}

// Add stores a value only if the key doesn't exist
func (c *DynamoDBCache) Add(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	fullKey := c.buildKey(key)

	// Use default TTL if not specified
	if ttl == 0 {
		ttl = c.ttl
	}

	// Marshal value to JSON
	data, err := json.Marshal(value)
	if err != nil {
		return false, fmt.Errorf("failed to marshal value: %w", err)
	}

	now := time.Now()
	item := DynamoDBCacheItem{
		Key:       fullKey,
		Value:     string(data),
		CreatedAt: now.Unix(),
	}

	if ttl > 0 {
		expiresAt := now.Add(ttl)
		item.ExpiresAt = expiresAt.Unix()
		item.TTL = expiresAt.Unix() // DynamoDB TTL
	}

	av, err := dynamodbattribute.MarshalMap(item)
	if err != nil {
		return false, fmt.Errorf("failed to marshal item: %w", err)
	}

	// Use conditional put to only add if key doesn't exist
	input := &dynamodb.PutItemInput{
		TableName:           aws.String(c.table),
		Item:                av,
		ConditionExpression: aws.String("attribute_not_exists(#key)"),
		ExpressionAttributeNames: map[string]*string{
			"#key": aws.String("key"),
		},
	}

	_, err = c.client.PutItemWithContext(ctx, input)
	if err != nil {
		// Check if condition failed (key already exists)
		if strings.Contains(err.Error(), "ConditionalCheckFailedException") {
			return false, nil // Key already exists
		}
		return false, err
	}

	return true, nil
}

// Pull retrieves and removes a value from the cache
func (c *DynamoDBCache) Pull(ctx context.Context, key string) (interface{}, error) {
	// First get the value
	value, err := c.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	// Then delete it
	if err := c.Delete(ctx, key); err != nil {
		return nil, err
	}

	return value, nil
}

// Put stores a value in the cache (alias for Set)
func (c *DynamoDBCache) Put(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return c.Set(ctx, key, value, ttl)
}

// RememberForever gets or sets a value using a callback without expiration
func (c *DynamoDBCache) RememberForever(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error) {
	return c.Remember(ctx, key, 0, callback)
}

// Missing checks if a key is missing from the cache
func (c *DynamoDBCache) Missing(ctx context.Context, key string) bool {
	return !c.Has(ctx, key)
}

// GetOrSet gets a value or sets it if missing
func (c *DynamoDBCache) GetOrSet(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error) {
	// Try to get existing value
	if existingValue, err := c.Get(ctx, key); err == nil {
		return existingValue, nil
	}

	// Set the new value
	if err := c.Set(ctx, key, value, ttl); err != nil {
		return nil, err
	}

	return value, nil
}

// Lock creates a cache lock
func (c *DynamoDBCache) Lock(ctx context.Context, key string, ttl time.Duration) (Lock, error) {
	lockKey := "lock:" + key
	owner := fmt.Sprintf("dynamodb_cache_%d", time.Now().UnixNano())
	return NewCacheLock(c, lockKey, owner, ttl), nil
}

// GetStats returns cache statistics
func (c *DynamoDBCache) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})
	stats["type"] = "dynamodb"
	stats["table"] = c.table
	stats["prefix"] = c.prefix
	stats["default_ttl"] = c.ttl
	stats["region"] = c.region
	stats["endpoint"] = c.endpoint

	return stats
}

// GetPrefix returns the cache prefix
func (c *DynamoDBCache) GetPrefix() string {
	return c.prefix
}
