package dump

import (
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

var ErrEventName = errors.New("укажите имя события из XML, например BeforeWrite")

type subscriptionObject struct {
	XMLName xml.Name
	Items   []struct {
		Properties []struct {
			Names    []string `xml:"Name"`
			Events   []string `xml:"Event"`
			Handlers []string `xml:"Handler"`
			Sources  []struct {
				Parts []struct {
					XMLName xml.Name
					Value   string     `xml:",chardata"`
					Nested  []struct{} `xml:",any"`
				} `xml:",any"`
			} `xml:"Source"`
		} `xml:"Properties"`
	} `xml:"EventSubscription"`
}

type Subscription struct {
	Path, Event, Handler string
	Sources              []SubscriptionSource
}
type SubscriptionSource struct{ Kind, Value string }

// Subscriptions filters by XML event, not by an inferred set of objects.
// Keep QName text and Type vs TypeSet for inspection at the reported path.
func Subscriptions(dir, event string) ([]Subscription, error) {
	if !identifier.MatchString(event) {
		return nil, ErrEventName
	}
	q, err := scanInventory[subscriptionObject](dir, "EventSubscriptions/", "", func(cfg declarations) []string { return cfg.Subscriptions }, inventorySelection{})
	if err != nil {
		return nil, err
	}
	var result []Subscription
	for _, name := range slices.Sorted(maps.Keys(q.entries)) {
		e := q.entries[name]
		path := q.prefix + name + ".xml"
		obj := e.object
		if !identifier.MatchString(name) || e.declarations != 1 || obj == nil || obj.XMLName.Local != "MetaDataObject" || len(obj.Items) != 1 || len(obj.Items[0].Properties) != 1 {
			return nil, fmt.Errorf("%q: нужны одна декларация EventSubscription в Configuration.xml и один объект с Properties", path)
		}
		p := obj.Items[0].Properties[0]
		if len(p.Names) != 1 || p.Names[0] != name || len(p.Events) != 1 || !identifier.MatchString(p.Events[0]) {
			return nil, fmt.Errorf("%q: проверьте Properties/Name и Event", path)
		}
		if p.Events[0] != event {
			continue
		}
		if len(p.Handlers) != 1 || strings.TrimSpace(p.Handlers[0]) == "" || len(p.Sources) != 1 || len(p.Sources[0].Parts) == 0 {
			return nil, fmt.Errorf("%q: нужны Source и Handler", path)
		}
		sub := Subscription{Path: path, Event: event, Handler: p.Handlers[0]}
		for _, part := range p.Sources[0].Parts {
			kind := part.XMLName.Local
			value := strings.TrimSpace(part.Value)
			if (kind != "Type" && kind != "TypeSet") || value == "" || len(part.Nested) != 0 {
				return nil, fmt.Errorf("%q: ожидался Source с Type или TypeSet", path)
			}
			sub.Sources = append(sub.Sources, SubscriptionSource{kind, value})
		}
		result = append(result, sub)
	}
	return result, nil
}
