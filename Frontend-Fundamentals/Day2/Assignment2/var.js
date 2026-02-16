function accept(x){
    console.log(typeof(x));
}

var abc = null;
var xyz;
accept(abc); // null is an object type
accept(xyz); // undefined is a data type