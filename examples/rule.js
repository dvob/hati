
function isAuthorized(project, project, claims) {
  var ns = claims["namespace"]
  if ( !ns ) {
    return false
  }

  var rootGroup = ns.split("/")[0]

  var name = rootGroup.split("-")[1]
  if ( !name ) {
    name = rootGroup.split("_")[1]
    if ( !name ) {
      return false
    }
  }

  if ( project == "pitc-"+name+"-private" ) {
    return true
  } else if ( project == "pitc-"+name+"-public" ) {
    return true
  }
  return false
}
