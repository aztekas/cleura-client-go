package cleura

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Get Cloud Profile Data.
// This can be used get available kubernetes versions,machine types and images suitable for
// specification in shoot clusters/ worker groups.
func (c *Client) GetCloudProfile(gardenDomain string) (*CloudProfile, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/gardener/v1/%s/cloudprofile", c.HostURL, gardenDomain), nil)
	if err != nil {
		return nil, err
	}
	var profiles []CloudProfile
	profileData, err := c.doRequest(req, 200)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(profileData, &profiles)
	if err != nil {
		return nil, err
	}
	return selectCleuraCloudProfile(profiles)
}

// Select by name rather than requiring the API to return only one profile.
func selectCleuraCloudProfile(profiles []CloudProfile) (*CloudProfile, error) {
	var selected *CloudProfile
	for i := range profiles {
		if profiles[i].Name != "cleuracloud" {
			continue
		}
		if selected != nil {
			return nil, fmt.Errorf("multiple cloud profiles named %q returned", "cleuracloud")
		}
		selected = &profiles[i]
	}
	if selected == nil {
		return nil, fmt.Errorf("cloud profile %q was not returned", "cleuracloud")
	}
	return selected, nil
}
