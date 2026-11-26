package main

import "net/http"

func getCat(req *http.Request) (int, any) {
	catID := req.PathValue("catId")
	cat, found := catsDatabase[catID]
	if found {
		Logger.Infof("Cat '%s' found", catID)
		return http.StatusOK, cat
	}

	Logger.Info("Cat not found")
	return http.StatusNotFound, "Cat not found"
}

func deleteCat(req *http.Request) (int, any) {
	catID := req.PathValue("catId")
	if _, found := catsDatabase[catID]; !found {
		Logger.Info("Cat not found")
		return http.StatusNotFound, "Cat not found"
	}

	delete(catsDatabase, catID)
	Logger.Infof("Cat '%s' deleted", catID)
	return http.StatusNoContent, nil
}
