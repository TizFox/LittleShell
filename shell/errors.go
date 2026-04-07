package shell

type ErrorCode int
type Error struct {
	msg string
	exit bool
}

const (
	NO_ERROR = 0
	UNRECOGNISED_COMMAND_ERROR = 1
	ARGS_ERROR = 2
	FLAGS_ERROR = 3

	QUIT_ERROR = 4
	CLEAR_ERROR = 5
	INFO_ERROR = 6

	INVALID_PATH_ERROR = 7

	FILE_CREATE_ERROR = 8
	FILE_MODIFY_ERROR = 9

	FILE_OPEN_ERROR = 10
	FILE_CLOSE_ERROR = 11
	FILE_READ_ERROR = 12
	FILE_WRITE_ERROR = 13

	PRINT_ERROR = 14
	
	// EVAL_ERROR = 14
		// SYNTAX etc...
)

var GLOBAL_ERROR_MAP map[ErrorCode]Error = map[ErrorCode]Error {
					  NO_ERROR:	Error{"No Error"                , false},
	UNRECOGNISED_COMMAND_ERROR:	Error{"Unrecognised Command"    , false},
					ARGS_ERROR:	Error{"Wrong Arguments"         , false},
				   FLAGS_ERROR: Error{"Wrong Flags"             , false},

					QUIT_ERROR:	Error{"Quit Failed"             , false},
				   CLEAR_ERROR:	Error{"Clear Failed"            , false},
					INFO_ERROR:	Error{"Info Failed"             , false},

			INVALID_PATH_ERROR: Error{"Invalid Path"            , false},

			 FILE_CREATE_ERROR: Error{"File Creation Failed"    , false},
			 FILE_MODIFY_ERROR: Error{"File Modification Failed", false},
			   FILE_OPEN_ERROR: Error{"Open File Failed"        , false},
			  FILE_CLOSE_ERROR: Error{"Close File Failed"       , false},
			   FILE_READ_ERROR: Error{"Read File Failed"        , false},
			  FILE_WRITE_ERROR: Error{"Write File Failed"       , false},

			 	   PRINT_ERROR: Error{"Print Failed"            , false},
}